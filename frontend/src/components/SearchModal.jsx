import { useState, useRef, useEffect } from 'react'
import { searchDocuments } from '../api'

export default function SearchModal({ onClose, onSelectDoc }) {
  const [query, setQuery] = useState('')
  const [results, setResults] = useState(null)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState(null)
  const inputRef = useRef(null)
  const timerRef = useRef(null)

  useEffect(() => {
    inputRef.current?.focus()
  }, [])

  useEffect(() => {
    if (!query.trim()) {
      setResults(null)
      return
    }

    clearTimeout(timerRef.current)
    timerRef.current = setTimeout(async () => {
      setLoading(true)
      setError(null)
      try {
        const data = await searchDocuments(query, 10)
        setResults(data)
      } catch (err) {
        setError(err.message)
      } finally {
        setLoading(false)
      }
    }, 400)

    return () => clearTimeout(timerRef.current)
  }, [query])

  const handleOverlay = (e) => {
    if (e.target === e.currentTarget) onClose()
  }

  return (
    <div className="modal-overlay" onClick={handleOverlay}>
      <div className="modal">
        <div className="modal-header">
          <h3>Semantic Search</h3>
          <button className="modal-close" onClick={onClose}>×</button>
        </div>

        <div className="modal-search">
          <input
            ref={inputRef}
            type="text"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder="Search across all documents..."
          />
        </div>

        <div className="modal-results">
          {loading && <div className="search-empty">Searching...</div>}
          {error && <div className="search-empty" style={{ color: '#fca5a5' }}>{error}</div>}
          {!loading && !error && results && results.length === 0 && (
            <div className="search-empty">No results found</div>
          )}
          {!loading && !error && results && results.map((r, i) => (
            <div key={i} className="search-result" onClick={() => { onSelectDoc(r.doc_id); onClose() }}>
              <div className="search-result-text">{r.text}</div>
              <div className="search-result-meta">
                Doc ID: {r.doc_id} · Similarity: {(r.distance * 100).toFixed(1)}%
              </div>
            </div>
          ))}
          {!loading && !error && !results && (
            <div className="search-empty">Type to search semantically across your documents</div>
          )}
        </div>
      </div>
    </div>
  )
}
