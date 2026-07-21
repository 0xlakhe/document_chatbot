import { useRef } from 'react'

export default function Sidebar({
  documents,
  activeId,
  uploading,
  healthOk,
  onSelect,
  onDelete,
  onUpload,
  onSearch,
}) {
  const fileRef = useRef(null)

  const handleFile = async (e) => {
    const file = e.target.files?.[0]
    if (!file) return
    await onUpload(file)
    e.target.value = ''
  }

  const handleDelete = (e, id) => {
    e.stopPropagation()
    onDelete(id)
  }

  return (
    <aside className="sidebar">
      <div className="sidebar-header">
        <h1>DocChat</h1>
        <div className={`health-dot ${healthOk ? 'online' : ''}`} title={healthOk ? 'Online' : 'Offline'} />
      </div>

      <div className="upload-area">
        <input ref={fileRef} type="file" accept=".txt,.pdf" onChange={handleFile} hidden />
        <button
          className="upload-btn"
          onClick={() => fileRef.current?.click()}
          disabled={uploading}
        >
          {uploading ? 'Uploading...' : '+ Upload Document'}
        </button>
      </div>

      <div className="doc-list">
        {documents.length === 0 ? (
          <div className="doc-list-empty">No documents yet</div>
        ) : (
          documents.map((doc) => (
            <div
              key={doc.id}
              className={`doc-item ${activeId === doc.id ? 'active' : ''}`}
              onClick={() => onSelect(doc.id)}
            >
              <span className="doc-icon">{doc.filename.endsWith('.pdf') ? '📄' : '📝'}</span>
              <div className="doc-info">
                <div className="doc-name">{doc.filename}</div>
                <div className="doc-meta">ID: {doc.id}</div>
              </div>
              <button className="doc-delete" onClick={(e) => handleDelete(e, doc.id)} title="Delete">
                ×
              </button>
            </div>
          ))
        )}
      </div>

      <div className="sidebar-footer">
        <button className="search-btn" onClick={onSearch}>🔍 Search across all documents</button>
      </div>
    </aside>
  )
}
