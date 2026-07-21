package store

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"sort"
	"sync"
)

type VectorEntry struct {
	Index int       `json:"index"`
	Text  string    `json:"text"`
	Vec   []float64 `json:"vec"`
}

type persistEntry struct {
	DocID int       `json:"doc_id"`
	Index int       `json:"index"`
	Text  string    `json:"text"`
	Vec   []float64 `json:"vec"`
}

type SearchResult struct {
	DocID    int     `json:"doc_id"`
	Text     string  `json:"text"`
	Distance float64 `json:"distance"`
}

type VectorStore struct {
	vectors map[int][]VectorEntry
	path    string
	mu      sync.RWMutex
}

func NewVectorStore(path string) *VectorStore {
	if path == "" {
		path = "vectors.json"
	}
	return &VectorStore{
		vectors: make(map[int][]VectorEntry),
		path:    path,
	}
}

func (v *VectorStore) Load() error {
	v.mu.Lock()
	defer v.mu.Unlock()

	data, err := os.ReadFile(v.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("reading vector file: %w", err)
	}
	if len(data) == 0 {
		return nil
	}

	var entries []persistEntry
	if err := json.Unmarshal(data, &entries); err != nil {
		return fmt.Errorf("unmarshalling vectors: %w", err)
	}

	v.vectors = make(map[int][]VectorEntry)
	for _, e := range entries {
		v.vectors[e.DocID] = append(v.vectors[e.DocID], VectorEntry{
			Index: e.Index,
			Text:  e.Text,
			Vec:   e.Vec,
		})
	}
	return nil
}

func (v *VectorStore) Save() error {
	v.mu.RLock()
	defer v.mu.RUnlock()

	var all []persistEntry
	for docID, entries := range v.vectors {
		for _, e := range entries {
			all = append(all, persistEntry{
				DocID: docID,
				Index: e.Index,
				Text:  e.Text,
				Vec:   e.Vec,
			})
		}
	}

	data, err := json.MarshalIndent(all, "", "  ")
	if err != nil {
		return fmt.Errorf("marshalling vectors: %w", err)
	}

	return os.WriteFile(v.path, data, 0644)
}

func (v *VectorStore) Store(docID int, chunks []string, vectors [][]float64) {
	v.mu.Lock()
	defer v.mu.Unlock()

	entries := make([]VectorEntry, len(chunks))
	for i := range chunks {
		entries[i] = VectorEntry{
			Index: i,
			Text:  chunks[i],
			Vec:   vectors[i],
		}
	}
	v.vectors[docID] = entries
}

func (v *VectorStore) Remove(docID int) {
	v.mu.Lock()
	defer v.mu.Unlock()
	delete(v.vectors, docID)
}

func (v *VectorStore) Search(queryVec []float64, topK int) []SearchResult {
	return v.SearchInDoc(queryVec, topK, 0)
}

func (v *VectorStore) SearchInDoc(queryVec []float64, topK int, docID int) []SearchResult {
	v.mu.RLock()
	defer v.mu.RUnlock()

	var scored []SearchResult
	for id, entries := range v.vectors {
		if docID > 0 && id != docID {
			continue
		}
		for _, e := range entries {
			sim := CosineSimilarity(queryVec, e.Vec)
			scored = append(scored, SearchResult{
				DocID:    id,
				Text:     e.Text,
				Distance: sim,
			})
		}
	}

	sort.Slice(scored, func(i, j int) bool {
		return scored[i].Distance > scored[j].Distance
	})

	if topK > 0 && len(scored) > topK {
		scored = scored[:topK]
	}
	return scored
}

func (v *VectorStore) RemoveDoc(docID int) {
	v.Remove(docID)
}

func (v *VectorStore) GetDocChunks(docID int) []VectorEntry {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return v.vectors[docID]
}

func CosineSimilarity(a, b []float64) float64 {
	if len(a) != len(b) || len(a) == 0 {
		return 0
	}

	var dot, normA, normB float64
	for i := range a {
		dot += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}

	denom := math.Sqrt(normA) * math.Sqrt(normB)
	if denom == 0 {
		return 0
	}
	return dot / denom
}
