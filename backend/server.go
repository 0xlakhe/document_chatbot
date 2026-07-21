package main

import (
	"bytes"
	"backend/ai"
	"backend/documents"
	"backend/store"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strconv"

	"github.com/ledongthuc/pdf"
)

type Server struct {
	docs     *documents.DocumentList
	storage  documents.Storage
	ai       *ai.Client
	embed    *ai.EmbeddingClient
	vectors  *store.VectorStore
}

func (s *Server) uploadHandler(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 20<<20) // 20MB limit

	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "missing file", http.StatusBadRequest)
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "file too large or unreadable", http.StatusBadRequest)
		return
	}

	text, err := extractText(header.Filename, data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	res := s.docs.Add(text, header.Filename)
	if err := s.storage.Save(s.docs.List()); err != nil {
		http.Error(w, "failed to save file", http.StatusInternalServerError)
		return
	}


	go func(docID int, content string) {
		chunks := chunkText(content, 1000, 200)
		if len(chunks) == 0 {
			return
		}
		vectors, err := s.embed.Embed(chunks, "document")
		if err != nil {
			fmt.Println("embedding error:", err)
			return
		}
		s.vectors.Store(docID, chunks, vectors)
		if err := s.vectors.Save(); err != nil {
			fmt.Println("vector save error:", err)
		}
	}(res.ID, text)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}

func (s *Server) deleteHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "not a valid number", http.StatusBadRequest)
		return
	}

	if err := s.docs.Delete(id); err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	if err := s.storage.Save(s.docs.List()); err != nil {
		http.Error(w, "error saving data", http.StatusInternalServerError)
		return
	}

	s.vectors.Remove(id)
	if err := s.vectors.Save(); err != nil {
		fmt.Println("vector save error:", err)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode("deleted successfully")
}

func (s *Server) listDocs(w http.ResponseWriter, r *http.Request) {
	allDocs := s.docs.List()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(allDocs)
}

type Prompt struct {
	Message string `json:"message"`
}

func (s *Server) ask(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "id should be valid number", http.StatusBadRequest)
		return
	}

	var msg Prompt
	if err := json.NewDecoder(r.Body).Decode(&msg); err != nil {
		http.Error(w, "failed to decode json body", http.StatusBadRequest)
		return
	}

	doc, err := s.docs.ListOne(id)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to get doc: %v", err), http.StatusBadRequest)
		return
	}

	fmt.Printf("[ask] docID=%d filename=%q content_len=%d\n", id, doc.Filename, len(doc.Content))

	// Always use the selected document's full content as context
	systemPrompt := "You are a helpful assistant. Answer questions based only on the following document:\n\n" + doc.Content
	res, err := s.ai.Ask(systemPrompt, msg.Message)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to get response: %v", err), http.StatusBadGateway)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}

func (s *Server) searchDocs(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	if query == "" {
		http.Error(w, "missing query parameter 'q'", http.StatusBadRequest)
		return
	}

	topK := 5
	if k := r.URL.Query().Get("k"); k != "" {
		if n, err := strconv.Atoi(k); err == nil && n > 0 {
			topK = n
		}
	}

	queryVecs, err := s.embed.Embed([]string{query}, "query")
	if err != nil {
		http.Error(w, fmt.Sprintf("embedding error: %v", err), http.StatusInternalServerError)
		return
	}

	results := s.vectors.Search(queryVecs[0], topK)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(results)
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func extractText(filename string, data []byte) (string, error) {
	ext := filepath.Ext(filename)
	switch ext {
	case ".txt":
		return string(data), nil
	case ".pdf":
		reader, err := pdf.NewReader(bytes.NewReader(data), int64(len(data)))
		if err != nil {
			return "", fmt.Errorf("opening pdf: %w", err)
		}
		textReader, err := reader.GetPlainText()
		if err != nil {
			return "", fmt.Errorf("extracting text from pdf: %w", err)
		}
		bodyBytes, err := io.ReadAll(textReader)
		if err != nil {
			return "", fmt.Errorf("reading pdf text buffer: %w", err)
		}
		return string(bodyBytes), nil
	default:
		return "", fmt.Errorf("unsupported file type: %s", ext)
	}
}
