package benchmarks

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"testing"

	"github.com/user/codesearch/pkg/index"
	"github.com/user/codesearch/pkg/search"
)

// generateCorpus creates a temporary directory with synthetic Go-like code files.
func generateCorpus(b *testing.B, numFiles int, linesPerFile int) string {
	b.Helper()
	dir := b.TempDir()

	keywords := []string{
		"func", "return", "if", "else", "for", "range", "var", "const",
		"type", "struct", "interface", "package", "import", "defer", "go",
		"chan", "select", "switch", "case", "break", "continue", "map",
	}
	identifiers := []string{
		"handleRequest", "processData", "validateInput", "parseConfig",
		"buildIndex", "searchFiles", "formatOutput", "closeConnection",
		"readBuffer", "writeResult", "computeHash", "sortEntries",
	}

	rng := rand.New(rand.NewSource(42))

	for i := 0; i < numFiles; i++ {
		var content string
		content += fmt.Sprintf("package pkg%d\n\n", i)
		content += "import \"fmt\"\n\n"

		for j := 0; j < linesPerFile; j++ {
			kw := keywords[rng.Intn(len(keywords))]
			id := identifiers[rng.Intn(len(identifiers))]
			content += fmt.Sprintf("%s %s_%d() { fmt.Println(\"%s\") }\n", kw, id, j, id)
		}

		path := filepath.Join(dir, fmt.Sprintf("file_%04d.go", i))
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			b.Fatalf("write corpus file: %v", err)
		}
	}

	return dir
}

// BenchmarkTrigramExtraction measures trigram extraction throughput.
func BenchmarkTrigramExtraction(b *testing.B) {
	// Generate ~1MB of synthetic code.
	data := make([]byte, 1024*1024)
	rng := rand.New(rand.NewSource(42))
	for i := range data {
		data[i] = byte(32 + rng.Intn(95)) // printable ASCII
	}

	b.SetBytes(int64(len(data)))
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		index.ExtractTrigrams(data)
	}
}

// BenchmarkTrigramExtractionWithPositions measures positional extraction.
func BenchmarkTrigramExtractionWithPositions(b *testing.B) {
	data := make([]byte, 1024*1024)
	rng := rand.New(rand.NewSource(42))
	for i := range data {
		data[i] = byte(32 + rng.Intn(95))
	}

	b.SetBytes(int64(len(data)))
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		index.ExtractTrigramsWithPositions(data)
	}
}

// BenchmarkIndexBuild measures indexing speed.
func BenchmarkIndexBuild(b *testing.B) {
	sizes := []struct {
		name  string
		files int
		lines int
	}{
		{"small_100files", 100, 50},
		{"medium_500files", 500, 100},
		{"large_1000files", 1000, 100},
	}

	for _, size := range sizes {
		b.Run(size.name, func(b *testing.B) {
			dir := generateCorpus(b, size.files, size.lines)

			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				builder := index.NewBuilder(index.WithWorkers(4))
				_, err := builder.BuildFromDirectory(dir)
				if err != nil {
					b.Fatalf("build failed: %v", err)
				}
			}
		})
	}
}

// BenchmarkSearch measures search query latency.
func BenchmarkSearch(b *testing.B) {
	dir := generateCorpus(b, 500, 100)
	builder := index.NewBuilder(index.WithWorkers(4))
	idx, err := builder.BuildFromDirectory(dir)
	if err != nil {
		b.Fatalf("build failed: %v", err)
	}

	engine := search.NewEngine(idx)

	benchmarks := []struct {
		name    string
		pattern string
	}{
		{"literal_short", "handleRequest"},
		{"literal_long", "processData_42"},
		{"regex_simple", "func\\s+\\w+"},
		{"regex_alternation", "(handleRequest|processData)"},
		{"regex_complex", "\\w+Request.*fmt\\.Print"},
	}

	for _, bm := range benchmarks {
		b.Run(bm.name, func(b *testing.B) {
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				_, err := engine.Search(bm.pattern, search.SearchOpts{Workers: 4})
				if err != nil {
					b.Fatalf("search failed: %v", err)
				}
			}
		})
	}
}

// BenchmarkPostingIntersect measures posting list intersection performance.
func BenchmarkPostingIntersect(b *testing.B) {
	sizes := []int{100, 1000, 10000}

	for _, size := range sizes {
		b.Run(fmt.Sprintf("size_%d", size), func(b *testing.B) {
			a := make(index.PostingList, size)
			bb := make(index.PostingList, size)
			for i := 0; i < size; i++ {
				a[i] = &index.PostingEntry{FileID: uint32(i * 2), Offsets: []uint32{0}}
				bb[i] = &index.PostingEntry{FileID: uint32(i*2 + 1), Offsets: []uint32{0}}
			}
			// Add some overlap.
			for i := 0; i < size/10; i++ {
				bb[i].FileID = a[i].FileID
			}

			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				index.Intersect(a, bb)
			}
		})
	}
}
