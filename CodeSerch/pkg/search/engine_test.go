package search

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/user/codesearch/pkg/index"
)

// setupTestIndex creates a temp directory with known files and builds an index.
func setupTestIndex(t *testing.T) (*index.Index, string) {
	t.Helper()

	dir := t.TempDir()

	// Create test files.
	files := map[string]string{
		"main.go": `package main

import "fmt"

func main() {
	fmt.Println("Hello, world!")
	greet("CodeSearch")
}

func greet(name string) {
	fmt.Printf("Welcome to %s\n", name)
}
`,
		"utils.go": `package main

import "strings"

func toUpper(s string) string {
	return strings.ToUpper(s)
}

func contains(haystack, needle string) bool {
	return strings.Contains(haystack, needle)
}
`,
		"readme.md": `# CodeSearch

A fast code search engine using trigram indexing.

## Features

- Fast indexing
- Regex support
- Language filtering
`,
		"app.py": `def main():
    print("Hello from Python!")
    name = "CodeSearch"
    greet(name)

def greet(name):
    print(f"Welcome to {name}")
`,
	}

	for name, content := range files {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatalf("write test file %s: %v", name, err)
		}
	}

	// Build index.
	builder := index.NewBuilder(index.WithWorkers(2))
	idx, err := builder.BuildFromDirectory(dir)
	if err != nil {
		t.Fatalf("build index: %v", err)
	}

	return idx, dir
}

func TestSearchLiteral(t *testing.T) {
	idx, _ := setupTestIndex(t)
	engine := NewEngine(idx)

	results, err := engine.Search("Hello", SearchOpts{})
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}

	if len(results) == 0 {
		t.Error("expected results for 'Hello'")
	}

	// Should find matches in main.go and app.py.
	foundGo := false
	foundPy := false
	for _, r := range results {
		if filepath.Ext(r.File) == ".go" {
			foundGo = true
		}
		if filepath.Ext(r.File) == ".py" {
			foundPy = true
		}
	}
	if !foundGo {
		t.Error("expected match in .go file")
	}
	if !foundPy {
		t.Error("expected match in .py file")
	}
}

func TestSearchRegex(t *testing.T) {
	idx, _ := setupTestIndex(t)
	engine := NewEngine(idx)

	results, err := engine.Search("func\\s+\\w+", SearchOpts{})
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}

	if len(results) == 0 {
		t.Error("expected results for regex 'func\\s+\\w+'")
	}
}

func TestSearchLanguageFilter(t *testing.T) {
	idx, _ := setupTestIndex(t)
	engine := NewEngine(idx)

	results, err := engine.Search("Hello", SearchOpts{Language: "go"})
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}

	for _, r := range results {
		if r.Language != "Go" {
			t.Errorf("expected Go language, got %q for file %s", r.Language, r.File)
		}
	}
}

func TestSearchMaxResults(t *testing.T) {
	idx, _ := setupTestIndex(t)
	engine := NewEngine(idx)

	results, err := engine.Search("CodeSearch", SearchOpts{MaxResults: 1})
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}

	if len(results) > 1 {
		t.Errorf("expected at most 1 result, got %d", len(results))
	}
}

func TestSearchNoResults(t *testing.T) {
	idx, _ := setupTestIndex(t)
	engine := NewEngine(idx)

	results, err := engine.Search("xyzzy_nonexistent_string_42", SearchOpts{})
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}

	if len(results) != 0 {
		t.Errorf("expected 0 results, got %d", len(results))
	}
}

func TestSearchContext(t *testing.T) {
	idx, _ := setupTestIndex(t)
	engine := NewEngine(idx)

	results, err := engine.Search("Println", SearchOpts{ContextLines: 2})
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}

	for _, r := range results {
		if len(r.Context) == 0 {
			t.Log("warning: no context lines returned")
		}
	}
}
