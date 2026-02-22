package index

import (
	"bytes"
	"testing"
	"time"
)

func TestCodecRoundTrip(t *testing.T) {
	// Build an index with known data.
	builder := NewBuilder()
	builder.AddFile("test/hello.go", []byte(`package main

import "fmt"

func main() {
	fmt.Println("Hello, world!")
}
`), "Go")

	builder.AddFile("test/utils.py", []byte(`def greet(name):
    print(f"Hello, {name}!")

if __name__ == "__main__":
    greet("world")
`), "Python")

	original := builder.Build()

	// Encode.
	var buf bytes.Buffer
	if err := Encode(original, &buf); err != nil {
		t.Fatalf("Encode failed: %v", err)
	}

	t.Logf("Encoded index size: %d bytes", buf.Len())

	// Decode.
	decoded, err := Decode(&buf)
	if err != nil {
		t.Fatalf("Decode failed: %v", err)
	}

	// Verify file count.
	if decoded.FileCount() != original.FileCount() {
		t.Errorf("FileCount: got %d, want %d", decoded.FileCount(), original.FileCount())
	}

	// Verify trigram count.
	if decoded.TrigramCount() != original.TrigramCount() {
		t.Errorf("TrigramCount: got %d, want %d", decoded.TrigramCount(), original.TrigramCount())
	}

	// Verify file metadata.
	for i := 0; i < original.FileCount(); i++ {
		origMeta := original.FileMetaByID(uint32(i))
		decMeta := decoded.FileMetaByID(uint32(i))

		if origMeta.Path != decMeta.Path {
			t.Errorf("File %d path: got %q, want %q", i, decMeta.Path, origMeta.Path)
		}
		if origMeta.Language != decMeta.Language {
			t.Errorf("File %d lang: got %q, want %q", i, decMeta.Language, origMeta.Language)
		}
		if origMeta.Size != decMeta.Size {
			t.Errorf("File %d size: got %d, want %d", i, decMeta.Size, origMeta.Size)
		}
	}

	// Verify that a search on the decoded index gives the same results.
	testTrigrams := ExtractTrigrams([]byte("Hello"))
	origResults := original.Search(testTrigrams, OpAND)
	decResults := decoded.Search(testTrigrams, OpAND)

	if len(origResults) != len(decResults) {
		t.Errorf("Search results count: got %d, want %d", len(decResults), len(origResults))
	}
}

func TestCodecInvalidMagic(t *testing.T) {
	buf := bytes.NewReader([]byte("XXXX"))
	_, err := Decode(buf)
	if err == nil {
		t.Error("expected error for invalid magic bytes")
	}
}

func TestCodecEmptyIndex(t *testing.T) {
	idx := NewIndex()
	idx.Stats.BuildDuration = time.Second

	var buf bytes.Buffer
	if err := Encode(idx, &buf); err != nil {
		t.Fatalf("Encode empty index: %v", err)
	}

	decoded, err := Decode(&buf)
	if err != nil {
		t.Fatalf("Decode empty index: %v", err)
	}

	if decoded.FileCount() != 0 {
		t.Errorf("expected 0 files, got %d", decoded.FileCount())
	}
	if decoded.TrigramCount() != 0 {
		t.Errorf("expected 0 trigrams, got %d", decoded.TrigramCount())
	}
}
