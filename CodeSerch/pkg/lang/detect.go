// Package lang provides programming language detection based on file extensions.
package lang

import (
	"path/filepath"
	"sort"
	"strings"
)

// extMap maps file extensions (without dot) to language names.
var extMap = map[string]string{
	// Go
	"go": "Go",
	// Python
	"py": "Python", "pyw": "Python", "pyx": "Python",
	// JavaScript / TypeScript
	"js": "JavaScript", "jsx": "JavaScript", "mjs": "JavaScript",
	"ts": "TypeScript", "tsx": "TypeScript",
	// Rust
	"rs": "Rust",
	// C / C++
	"c": "C", "h": "C",
	"cc": "C++", "cpp": "C++", "cxx": "C++", "hpp": "C++", "hxx": "C++", "hh": "C++",
	// Java
	"java": "Java",
	// Kotlin
	"kt": "Kotlin", "kts": "Kotlin",
	// C#
	"cs": "C#",
	// Swift
	"swift": "Swift",
	// Ruby
	"rb": "Ruby", "erb": "Ruby",
	// PHP
	"php": "PHP",
	// Scala
	"scala": "Scala", "sc": "Scala",
	// Perl
	"pl": "Perl", "pm": "Perl",
	// Lua
	"lua": "Lua",
	// R
	"r": "R", "R": "R",
	// Shell
	"sh": "Shell", "bash": "Shell", "zsh": "Shell", "fish": "Shell",
	"ps1": "PowerShell", "psm1": "PowerShell",
	// Web
	"html": "HTML", "htm": "HTML",
	"css": "CSS", "scss": "SCSS", "sass": "Sass", "less": "Less",
	// Data / Config
	"json": "JSON", "yaml": "YAML", "yml": "YAML", "toml": "TOML",
	"xml": "XML", "svg": "SVG",
	// Markdown / Docs
	"md": "Markdown", "rst": "reStructuredText", "txt": "Text",
	// SQL
	"sql": "SQL",
	// Dart
	"dart": "Dart",
	// Elixir / Erlang
	"ex": "Elixir", "exs": "Elixir",
	"erl": "Erlang", "hrl": "Erlang",
	// Haskell
	"hs": "Haskell", "lhs": "Haskell",
	// Clojure
	"clj": "Clojure", "cljs": "Clojure", "cljc": "Clojure",
	// OCaml
	"ml": "OCaml", "mli": "OCaml",
	// Zig
	"zig": "Zig",
	// Nim
	"nim": "Nim",
	// V
	"v": "V",
	// Makefile
	"Makefile": "Makefile", "makefile": "Makefile",
	// Docker
	"Dockerfile": "Dockerfile",
	// Proto
	"proto": "Protobuf",
	// GraphQL
	"graphql": "GraphQL", "gql": "GraphQL",
}

// Detect returns the programming language of a file based on its extension.
// Returns "Unknown" if the language cannot be determined.
func Detect(filename string) string {
	base := filepath.Base(filename)

	// Check special filenames first.
	switch base {
	case "Makefile", "makefile", "GNUmakefile":
		return "Makefile"
	case "Dockerfile":
		return "Dockerfile"
	case "Vagrantfile":
		return "Ruby"
	case "Gemfile":
		return "Ruby"
	case "Rakefile":
		return "Ruby"
	}

	ext := filepath.Ext(filename)
	if ext == "" {
		return "Unknown"
	}
	ext = ext[1:] // remove leading dot

	if lang, ok := extMap[ext]; ok {
		return lang
	}
	return "Unknown"
}

// Supported returns a sorted list of all supported language names.
func Supported() []string {
	seen := make(map[string]struct{})
	for _, lang := range extMap {
		seen[lang] = struct{}{}
	}

	langs := make([]string, 0, len(seen))
	for lang := range seen {
		langs = append(langs, lang)
	}
	sort.Strings(langs)
	return langs
}

// Extensions returns all file extensions associated with a language.
func Extensions(language string) []string {
	language = strings.ToLower(language)
	var exts []string
	for ext, lang := range extMap {
		if strings.ToLower(lang) == language {
			exts = append(exts, "."+ext)
		}
	}
	sort.Strings(exts)
	return exts
}
