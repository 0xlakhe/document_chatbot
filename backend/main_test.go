package main

import (
	"testing"
)

func TestChunkText(t *testing.T) {
	tests := []struct {
		name      string
		text      string
		chunkSize int
		overlap   int
		wantLen   int
		wantFirst string
		wantLast  string
	}{
		{
			name:      "basic",
			text:      "ABCDEFGHIJKLMNOPQRSTUVWXYZ",
			chunkSize: 10,
			overlap:   3,
			wantLen:   4,
			wantFirst: "ABCDEFGHIJ",
			wantLast:  "VWXYZ",
		},
		{
			name:      "no_overlap",
			text:      "ABCDEFGHIJ",
			chunkSize: 5,
			overlap:   0,
			wantLen:   2,
			wantFirst: "ABCDE",
			wantLast:  "FGHIJ",
		},
		{
			name:      "empty_text",
			text:      "",
			chunkSize: 10,
			overlap:   3,
			wantLen:   1,
			wantFirst: "",
		},
		{
			name:      "text_shorter_than_chunk",
			text:      "ABC",
			chunkSize: 10,
			overlap:   3,
			wantLen:   1,
			wantFirst: "ABC",
			wantLast:  "ABC",
		},
		{
			name:      "zero_chunk_size",
			text:      "ABC",
			chunkSize: 0,
			overlap:   0,
			wantLen:   1,
			wantFirst: "ABC",
			wantLast:  "ABC",
		},
		{
			name:      "overlap_equals_chunk",
			text:      "ABC",
			chunkSize: 3,
			overlap:   3,
			wantLen:   1,
			wantFirst: "ABC",
			wantLast:  "ABC",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chunks := chunkText(tt.text, tt.chunkSize, tt.overlap)
			if len(chunks) != tt.wantLen {
				t.Errorf("chunkText() returned %d chunks, want %d", len(chunks), tt.wantLen)
				for i, c := range chunks {
					t.Logf("  [%d]: %q", i, c)
				}
				return
			}
			if len(chunks) > 0 && chunks[0] != tt.wantFirst {
				t.Errorf("first chunk = %q, want %q", chunks[0], tt.wantFirst)
			}
			if len(chunks) > 0 && chunks[len(chunks)-1] != tt.wantLast {
				t.Errorf("last chunk = %q, want %q", chunks[len(chunks)-1], tt.wantLast)
			}
		})
	}
}

func TestChunkTextCoverage(t *testing.T) {
	// Verify all characters are covered with overlap
	text := "ABCDEFGHIJKLMNOP"
	chunks := chunkText(text, 6, 2)

	// Concatenate unique chars (accounting for overlap)
	seen := make(map[byte]bool)
	for _, chunk := range chunks {
		for i := 0; i < len(chunk); i++ {
			seen[chunk[i]] = true
		}
	}

	for i := 0; i < len(text); i++ {
		if !seen[text[i]] {
			t.Errorf("character %c at position %d not covered by any chunk", text[i], i)
		}
	}
}

func TestExtractText(t *testing.T) {
	t.Run("txt_file", func(t *testing.T) {
		data := []byte("hello world")
		text, err := extractText("test.txt", data)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if text != "hello world" {
			t.Errorf("got %q, want %q", text, "hello world")
		}
	})

	t.Run("unsupported_extension", func(t *testing.T) {
		_, err := extractText("test.docx", []byte("data"))
		if err == nil {
			t.Error("expected error for unsupported file type")
		}
	})
}
