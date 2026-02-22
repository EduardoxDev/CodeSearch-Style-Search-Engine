package lang

import (
	"testing"
)

func TestDetect(t *testing.T) {
	tests := []struct {
		filename string
		want     string
	}{
		{"main.go", "Go"},
		{"app.py", "Python"},
		{"script.js", "JavaScript"},
		{"style.css", "CSS"},
		{"index.html", "HTML"},
		{"server.ts", "TypeScript"},
		{"lib.rs", "Rust"},
		{"main.c", "C"},
		{"main.cpp", "C++"},
		{"App.java", "Java"},
		{"main.swift", "Swift"},
		{"app.rb", "Ruby"},
		{"config.yaml", "YAML"},
		{"data.json", "JSON"},
		{"query.sql", "SQL"},
		{"README.md", "Markdown"},
		{"deploy.sh", "Shell"},
		{"Makefile", "Makefile"},
		{"Dockerfile", "Dockerfile"},
		{"unknown.xyz", "Unknown"},
		{"noext", "Unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.filename, func(t *testing.T) {
			got := Detect(tt.filename)
			if got != tt.want {
				t.Errorf("Detect(%q) = %q, want %q", tt.filename, got, tt.want)
			}
		})
	}
}

func TestSupported(t *testing.T) {
	langs := Supported()
	if len(langs) < 20 {
		t.Errorf("expected at least 20 supported languages, got %d", len(langs))
	}

	// Verify sorted.
	for i := 1; i < len(langs); i++ {
		if langs[i] < langs[i-1] {
			t.Errorf("languages not sorted: %q < %q at index %d", langs[i], langs[i-1], i)
		}
	}
}

func TestExtensions(t *testing.T) {
	exts := Extensions("Go")
	if len(exts) == 0 {
		t.Error("expected extensions for Go")
	}

	found := false
	for _, ext := range exts {
		if ext == ".go" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected .go in extensions: %v", exts)
	}
}
