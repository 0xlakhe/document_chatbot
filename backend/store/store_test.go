package store

import (
	"math"
	"os"
	"path/filepath"
	"testing"
)

func TestCosineSimilarity(t *testing.T) {
	tests := []struct {
		name string
		a, b []float64
		want float64
	}{
		{"identical", []float64{1, 0, 0}, []float64{1, 0, 0}, 1.0},
		{"orthogonal", []float64{1, 0, 0}, []float64{0, 1, 0}, 0.0},
		{"opposite", []float64{1, 0}, []float64{-1, 0}, -1.0},
		{"similar", []float64{1, 2, 3}, []float64{1, 2, 3}, 1.0},
		{"different_length", []float64{1, 2}, []float64{1, 2, 3}, 0.0},
		{"empty", []float64{}, []float64{}, 0.0},
		{"nil", nil, nil, 0.0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CosineSimilarity(tt.a, tt.b)
			if math.Abs(got-tt.want) > 1e-9 {
				t.Errorf("CosineSimilarity(%v, %v) = %f, want %f", tt.a, tt.b, got, tt.want)
			}
		})
	}
}

func TestVectorStoreStoreAndSearch(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "vectors.json")
	vs := NewVectorStore(path)

	// Store vectors for doc 1
	chunks := []string{"hello world", "foo bar"}
	vectors := [][]float64{{1, 0, 0}, {0, 1, 0}}
	vs.Store(1, chunks, vectors)

	// Search for "hello world" direction
	results := vs.Search([]float64{1, 0, 0}, 2)
	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}
	if results[0].Text != "hello world" {
		t.Errorf("expected top result 'hello world', got '%s'", results[0].Text)
	}
	if results[0].DocID != 1 {
		t.Errorf("expected docID 1, got %d", results[0].DocID)
	}
	if math.Abs(results[0].Distance-1.0) > 1e-9 {
		t.Errorf("expected distance 1.0, got %f", results[0].Distance)
	}
}

func TestVectorStoreRemove(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "vectors.json")
	vs := NewVectorStore(path)

	vs.Store(1, []string{"a"}, [][]float64{{1, 0}})
	vs.Store(2, []string{"b"}, [][]float64{{0, 1}})

	results := vs.Search([]float64{1, 0}, 10)
	if len(results) != 2 {
		t.Fatalf("expected 2 results before remove, got %d", len(results))
	}

	vs.Remove(1)
	results = vs.Search([]float64{1, 0}, 10)
	if len(results) != 1 {
		t.Fatalf("expected 1 result after remove, got %d", len(results))
	}
	if results[0].DocID != 2 {
		t.Errorf("expected remaining docID 2, got %d", results[0].DocID)
	}
}

func TestVectorStoreTopK(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "vectors.json")
	vs := NewVectorStore(path)

	vs.Store(1, []string{"a", "b", "c"}, [][]float64{{1, 0}, {0.9, 0.1}, {0.8, 0.2}})

	results := vs.Search([]float64{1, 0}, 2)
	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}
	// First result should be most similar
	if results[0].Distance < results[1].Distance {
		t.Error("results should be sorted by descending similarity")
	}
}

func TestVectorStorePersistence(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "vectors.json")

	// Store and save
	vs1 := NewVectorStore(path)
	vs1.Store(1, []string{"hello"}, [][]float64{{1, 2, 3}})
	vs1.Store(2, []string{"world"}, [][]float64{{4, 5, 6}})
	if err := vs1.Save(); err != nil {
		t.Fatalf("save error: %v", err)
	}

	// Load in new instance
	vs2 := NewVectorStore(path)
	if err := vs2.Load(); err != nil {
		t.Fatalf("load error: %v", err)
	}

	results := vs2.Search([]float64{1, 2, 3}, 10)
	if len(results) != 2 {
		t.Fatalf("expected 2 results after reload, got %d", len(results))
	}

	// Find the "hello" entry
	var found bool
	for _, r := range results {
		if r.Text == "hello" && r.DocID == 1 {
			found = true
			if math.Abs(r.Distance-1.0) > 1e-9 {
				t.Errorf("expected distance 1.0 for identical vector, got %f", r.Distance)
			}
		}
	}
	if !found {
		t.Error("expected to find 'hello' in search results after reload")
	}
}

func TestVectorStoreLoadNonExistent(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "nonexistent.json")
	vs := NewVectorStore(path)

	if err := vs.Load(); err != nil {
		t.Fatalf("loading non-existent file should not error, got: %v", err)
	}

	results := vs.Search([]float64{1}, 10)
	if len(results) != 0 {
		t.Errorf("expected 0 results from empty store, got %d", len(results))
	}
}

func TestVectorStoreOverwrite(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "vectors.json")
	vs := NewVectorStore(path)

	vs.Store(1, []string{"old"}, [][]float64{{1, 0}})
	vs.Store(1, []string{"new"}, [][]float64{{0, 1}})

	results := vs.Search([]float64{1, 0}, 10)
	if len(results) != 1 {
		t.Fatalf("expected 1 result after overwrite, got %d", len(results))
	}
	if results[0].Text != "new" {
		t.Errorf("expected overwritten text 'new', got '%s'", results[0].Text)
	}
}

func TestNewVectorStoreDefaultPath(t *testing.T) {
	// Save and restore working directory
	origDir, _ := os.Getwd()
	dir := t.TempDir()
	os.Chdir(dir)
	defer os.Chdir(origDir)

	vs := NewVectorStore("")
	if vs.path != "vectors.json" {
		t.Errorf("expected default path 'vectors.json', got '%s'", vs.path)
	}
}

func TestSearchInDoc(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "vectors.json")
	vs := NewVectorStore(path)

	// Doc 1: about cats
	vs.Store(1, []string{"cats are cute", "cats sleep a lot"}, [][]float64{{0.9, 0.1}, {0.8, 0.2}})
	// Doc 2: about dogs
	vs.Store(2, []string{"dogs are loyal", "dogs play fetch"}, [][]float64{{0.1, 0.9}, {0.2, 0.8}})

	// Global search should return results from both docs
	all := vs.Search([]float64{0.9, 0.1}, 10)
	if len(all) != 4 {
		t.Fatalf("expected 4 global results, got %d", len(all))
	}

	// Search only in doc 2
	doc2 := vs.SearchInDoc([]float64{0.9, 0.1}, 10, 2)
	if len(doc2) != 2 {
		t.Fatalf("expected 2 results for doc 2, got %d", len(doc2))
	}
	for _, r := range doc2 {
		if r.DocID != 2 {
			t.Errorf("expected docID 2, got %d", r.DocID)
		}
	}

	// Search only in doc 1
	doc1 := vs.SearchInDoc([]float64{0.9, 0.1}, 10, 1)
	if len(doc1) != 2 {
		t.Fatalf("expected 2 results for doc 1, got %d", len(doc1))
	}
	for _, r := range doc1 {
		if r.DocID != 1 {
			t.Errorf("expected docID 1, got %d", r.DocID)
		}
	}

	// docID 0 means search all (same as Search)
	allViaZero := vs.SearchInDoc([]float64{0.9, 0.1}, 10, 0)
	if len(allViaZero) != 4 {
		t.Fatalf("expected 4 results for docID 0, got %d", len(allViaZero))
	}
}
