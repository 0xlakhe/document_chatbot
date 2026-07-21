const BASE = '/api'

export async function checkHealth() {
  const res = await fetch(`${BASE}/health`)
  return res.json()
}

export async function listDocuments() {
  const res = await fetch(`${BASE}/documents`)
  if (!res.ok) throw new Error('Failed to fetch documents')
  return res.json()
}

export async function uploadDocument(file) {
  const form = new FormData()
  form.append('file', file)
  const res = await fetch(`${BASE}/documents`, { method: 'POST', body: form })
  if (!res.ok) {
    const err = await res.text()
    throw new Error(err)
  }
  return res.json()
}

export async function deleteDocument(id) {
  const res = await fetch(`${BASE}/documents/${id}`, { method: 'DELETE' })
  if (!res.ok) throw new Error('Failed to delete')
  return res.json()
}

export async function askDocument(id, message) {
  const res = await fetch(`${BASE}/documents/${id}/ask`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ message }),
  })
  if (!res.ok) {
    const err = await res.text()
    throw new Error(err)
  }
  return res.json()
}

export async function searchDocuments(query, k = 5) {
  const res = await fetch(`${BASE}/documents/search?q=${encodeURIComponent(query)}&k=${k}`)
  if (!res.ok) throw new Error('Search failed')
  return res.json()
}
