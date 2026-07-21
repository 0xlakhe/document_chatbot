import { useState, useRef, useEffect } from 'react'

export default function ChatView({ doc, messages, onMessagesChange, onSend }) {
  const [input, setInput] = useState('')
  const [loading, setLoading] = useState(false)
  const messagesRef = useRef(null)

  useEffect(() => {
    setInput('')
  }, [doc?.id])

  useEffect(() => {
    if (messagesRef.current) {
      messagesRef.current.scrollTop = messagesRef.current.scrollHeight
    }
  }, [messages, loading])

  const handleSend = async () => {
    const text = input.trim()
    if (!text || loading) return

    setInput('')
    onMessagesChange((prev) => [...prev, { role: 'user', text }])
    setLoading(true)

    try {
      const reply = await onSend(text)
      onMessagesChange((prev) => [...prev, { role: 'assistant', text: reply }])
    } catch (err) {
      onMessagesChange((prev) => [...prev, { role: 'error', text: err.message }])
    } finally {
      setLoading(false)
    }
  }

  const handleKey = (e) => {
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault()
      handleSend()
    }
  }

  return (
    <div className="main">
      <div className="chat-header">
        <span>{doc.filename.endsWith('.pdf') ? '📄' : '📝'}</span>
        <h2>{doc.filename}</h2>
      </div>

      <div className="messages" ref={messagesRef}>
        {messages.length === 0 && (
          <div className="welcome" style={{ flex: 'unset', padding: '40px 0' }}>
            <p style={{ color: 'var(--text-muted)' }}>Ask a question about this document</p>
          </div>
        )}
        {messages.map((msg, i) => (
          <div key={i} className={`message ${msg.role}`}>
            {msg.text}
          </div>
        ))}
        {loading && <div className="message loading">Thinking...</div>}
      </div>

      <div className="chat-input">
        <input
          type="text"
          value={input}
          onChange={(e) => setInput(e.target.value)}
          onKeyDown={handleKey}
          placeholder="Ask a question..."
          disabled={loading}
        />
        <button onClick={handleSend} disabled={loading || !input.trim()}>
          Send
        </button>
      </div>
    </div>
  )
}
