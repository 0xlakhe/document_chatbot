package main

import (
	"context"
	"backend/ai"
	"backend/documents"
	"backend/store"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Overload(); err != nil {
		fmt.Println("warning: no .env file found")
	}

	apiKey := os.Getenv("ANTHROPIC_API_KEY")
	if apiKey == "" {
		fmt.Println("fatal: ANTHROPIC_API_KEY not set")
		os.Exit(1)
	}
	url := os.Getenv("URL")
	if url == "" {
		fmt.Println("fatal: URL not set")
		os.Exit(1)
	}
	model := os.Getenv("MODEL")
	if model == "" {
		fmt.Println("fatal: MODEL not set")
		os.Exit(1)
	}

	voyageKey := os.Getenv("VOYAGE_API_KEY")
	if voyageKey == "" {
		fmt.Println("fatal: VOYAGE_API_KEY not set")
		os.Exit(1)
	}

	chat := ai.NewClient(apiKey, url, model)
	embedModel := os.Getenv("EMBED_MODEL")
	embed := ai.NewEmbeddingClient(voyageKey, "https://api.voyageai.com/v1/embeddings", embedModel)

	// Load documents
	storage := documents.NewFile("docs.json")
	docs := &documents.DocumentList{}
	loaded, err := storage.Load()
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			fmt.Println("warning: could not load documents:", err)
		}
	} else {
		docs.Load(loaded)
	}

	// Load vector store
	vectorStore := store.NewVectorStore("vectors.json")
	if err := vectorStore.Load(); err != nil {
		fmt.Println("warning: could not load vectors:", err)
	}

	server := Server{
		docs:    docs,
		storage: storage,
		ai:      chat,
		embed:   embed,
		vectors: vectorStore,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", server.health)
	mux.HandleFunc("GET /documents", server.listDocs)
	mux.HandleFunc("POST /documents", server.uploadHandler)
	mux.HandleFunc("DELETE /documents/{id}", server.deleteHandler)
	mux.HandleFunc("POST /documents/{id}/ask", server.ask)
	mux.HandleFunc("GET /documents/search", server.searchDocs)

	// Serve React frontend from frontend/dist/
	staticDir := "../frontend/dist"
	if _, err := os.Stat(staticDir); err == nil {
		fileServer := http.FileServer(http.Dir(staticDir))
		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			// Try to serve the file, fall back to index.html for SPA routing
			path := staticDir + r.URL.Path
			if _, err := os.Stat(path); os.IsNotExist(err) {
				http.ServeFile(w, r, staticDir+"/index.html")
				return
			}
			fileServer.ServeHTTP(w, r)
		})
		fmt.Println("serving frontend from", staticDir)
	} else {
		fmt.Println("frontend not found at", staticDir, "- API only mode")
	}

	// Strip /api prefix so frontend can call /api/* in both dev and production
	apiStripper := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if len(r.URL.Path) >= 4 && r.URL.Path[:4] == "/api" {
			r.URL.Path = r.URL.Path[4:]
			if r.URL.Path == "" {
				r.URL.Path = "/"
			}
		}
		mux.ServeHTTP(w, r)
	})

	srv := &http.Server{Addr: ":8080", Handler: corsMiddleware(apiStripper)}
	go func() {
		fmt.Println("server running on :8080")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Println("server error:", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)
	<-stop
	fmt.Println("shutting down...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	srv.Shutdown(ctx)
}

func chunkText(text string, chunkSize int, overlap int) []string {
	var chunks []string
	if len(text) == 0 || chunkSize <= 0 || overlap >= chunkSize {
		return []string{text}
	}
	step := chunkSize - overlap
	for i := 0; i < len(text); i += step {
		end := min(i+chunkSize, len(text))
		chunks = append(chunks, text[i:end])
		if end == len(text) {
			break
		}
	}
	return chunks
}
