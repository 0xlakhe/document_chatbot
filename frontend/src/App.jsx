import { useState, useEffect, useCallback } from 'react'
import Sidebar from './components/Sidebar'
import ChatView from './components/ChatView'
import SearchModal from './components/SearchModal'
import * as api from './api'

function loadChats() {
  try {
    return JSON.parse(localStorage.getItem('docchat_chats') || '{}')
  } catch {
    return {}
  }
}

export default function App() {
  const [docs, setDocs] = useState([])
  const [activeId, setActiveId] = useState(null)
  const [uploading, setUploading] = useState(false)
  const [healthOk, setHealthOk] = useState(false)
  const [showSearch, setShowSearch] = useState(false)
  const [chats, setChats] = useState(loadChats)

  const refreshDocs = useCallback(async () => {
    try {
      const data = await api.listDocuments()
      setDocs(Array.isArray(data) ? data : [])
    } catch {
      setDocs([])
    }
  }, [])

  const checkHealth = useCallback(async () => {
    try {
      await api.checkHealth()
      setHealthOk(true)
    } catch {
      setHealthOk(false)
    }
  }, [])

  useEffect(() => {
    refreshDocs()
    checkHealth()
    const interval = setInterval(checkHealth, 15000)
    return () => clearInterval(interval)
  }, [refreshDocs, checkHealth])

  useEffect(() => {
    localStorage.setItem('docchat_chats', JSON.stringify(chats))
  }, [chats])

  const handleUpload = async (file) => {
    setUploading(true)
    try {
      const newDoc = await api.uploadDocument(file)
      await refreshDocs()
      if (newDoc?.id) setActiveId(newDoc.id)
    } catch (err) {
      alert(`Upload failed: ${err.message}`)
    } finally {
      setUploading(false)
    }
  }

  const handleDelete = async (id) => {
    try {
      await api.deleteDocument(id)
      if (activeId === id) setActiveId(null)
      setChats((prev) => {
        const next = { ...prev }
        delete next[id]
        return next
      })
      await refreshDocs()
    } catch (err) {
      alert(`Delete failed: ${err.message}`)
    }
  }

  const handleAsk = async (message) => {
    const reply = await api.askDocument(activeId, message)
    return reply
  }

  const setMessages = (docId, updater) => {
    setChats((prev) => ({
      ...prev,
      [docId]: typeof updater === 'function' ? updater(prev[docId] || []) : updater,
    }))
  }

  const activeDoc = docs.find((d) => d.id === activeId) || null

  return (
    <div className="app">
      <Sidebar
        documents={docs}
        activeId={activeId}
        uploading={uploading}
        healthOk={healthOk}
        onSelect={setActiveId}
        onDelete={handleDelete}
        onUpload={handleUpload}
        onSearch={() => setShowSearch(true)}
      />

      {activeDoc ? (
        <ChatView
          doc={activeDoc}
          messages={chats[activeId] || []}
          onMessagesChange={(updater) => setMessages(activeId, updater)}
          onSend={handleAsk}
        />
      ) : (
        <div className="main">
          <div className="welcome">
            <div className="welcome-icon">💬</div>
            <h2>Welcome to DocChat</h2>
            <p>Upload a document and select it to start chatting</p>
          </div>
        </div>
      )}

      {showSearch && (
        <SearchModal
          onClose={() => setShowSearch(false)}
          onSelectDoc={(id) => setActiveId(id)}
        />
      )}
    </div>
  )
}
