# DocChat

A document chat application built in Go + React. Upload `.txt` or `.pdf` files, then ask questions about them using AI with RAG (Retrieval-Augmented Generation).

## Architecture

```
Upload → Extract Text → Chunk → Embed (Voyage AI) → Store Vectors
                                                           ↓
Ask Question → Embed Query → Cosine Similarity Search → Top-K Chunks → LLM (Claude-compatible)
```

## Setup

1. Copy `.env.example` to `.env` and fill in your keys:

```bash
cp backend/.env.example backend/.env
```

2. Required environment variables:

| Variable | Description |
|---|---|
| `ANTHROPIC_API_KEY` | API key for the LLM (Claude-compatible endpoint) |
| `URL` | LLM API endpoint URL |
| `MODEL` | LLM model name |
| `VOYAGE_API_KEY` | API key for Voyage AI embeddings |
| `EMBED_MODEL` | (Optional) Embedding model, defaults to `voyage-2` |

3. Build the frontend:

```bash
cd frontend && npm install && npm run build && cd ..
```

4. Start the server:

```bash
cd backend && go run .
```

Server starts on `:8080` with the React frontend served at the root.

## Development

For frontend hot-reload during development, run both servers in separate terminals:

```bash
# Terminal 1: Go API server
cd backend && go run .

# Terminal 2: Vite dev server (proxies /api to :8080)
cd frontend && npm run dev
```

Open `http://localhost:3000` for the dev server with hot reload.

## API Endpoints

All endpoints are accessible at both `/path` and `/api/path`.

### Health Check

```
GET /health
```

### Upload Document

```
POST /documents
Content-Type: multipart/form-data
```

Field: `file` — `.txt` or `.pdf` file (max 20MB)

### List Documents

```
GET /documents
```

### Delete Document

```
DELETE /documents/{id}
```

### Ask Question

```
POST /documents/{id}/ask
Content-Type: application/json

{"message": "What is this document about?"}
```

### Search Documents

```
GET /documents/search?q=your+query&k=5
```

## Project Structure

```
docchat/
├── backend/
│   ├── main.go              # Entry point, routing, static file serving
│   ├── server.go            # HTTP handlers, text extraction
│   ├── main_test.go         # Tests for chunkText, extractText
│   ├── go.mod / go.sum      # Go module
│   ├── .env                 # Environment variables (gitignored)
│   ├── docs.json            # Document persistence (gitignored)
│   ├── vectors.json         # Vector embeddings (gitignored)
│   ├── ai/
│   │   ├── client.go        # LLM API client
│   │   └── embeddings.go    # Voyage AI embedding client
│   ├── documents/
│   │   ├── document.go      # Document model and in-memory store
│   │   └── storage.go       # JSON file persistence
│   └── store/
│       ├── store.go         # Vector store with cosine similarity
│       └── store_test.go    # Vector store tests
└── frontend/
    ├── src/
    │   ├── App.jsx           # Main component, chat state, localStorage
    │   ├── api.js            # API client (fetch wrappers)
    │   └── components/
    │       ├── Sidebar.jsx   # Document list, upload, search
    │       ├── ChatView.jsx  # Chat interface
    │       └── SearchModal.jsx # Semantic search modal
    └── dist/                 # Built frontend (served by Go)
```

## Testing

```bash
cd backend && go test ./...
```
