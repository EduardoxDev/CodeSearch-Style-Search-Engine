# CodeSearch

<p align="center">
  <strong>⚡ Trigram-indexed local code search engine written in Go</strong>
</p>

<p align="center">
  <a href="#features">Features</a> •
  <a href="#quick-start">Quick Start</a> •
  <a href="#architecture">Architecture</a> •
  <a href="#benchmarks">Benchmarks</a> •
  <a href="#cli-reference">CLI Reference</a> •
  <a href="#comparison">Comparison</a>
</p>

---

## What Is It?

CodeSearch is a **fast, trigram-indexed search engine** for local codebases. It builds an inverted trigram index over your source files, then uses that index to answer regex queries in **milliseconds** — even across millions of lines of code.

Inspired by [Google Code Search](https://swtch.com/~rsc/regexp/regexp4.html) and [Zoekt](https://github.com/sourcegraph/zoekt), CodeSearch brings the same trigram-based approach to your local development workflow.

## Features

| Feature | Description |
|---------|-------------|
| **⚡ Trigram Index** | 3-byte inverted index with delta-encoded posting lists |
| **🔍 Regex Search** | Full Go-compatible regex with trigram-accelerated filtering |
| **🌍 40+ Languages** | Automatic detection and filtering by file extension |
| **🧵 Heavy Parallelism** | Worker pool for both indexing and search verification |
| **📦 Binary Index** | Compact on-disk format with varint encoding |
| **🎨 Color Output** | grep-like results with ANSI color highlighting |
| **🐳 Docker** | Multi-stage build producing a ~15 MB Alpine image |

## Quick Start

### Build from Source

```bash
# Clone and build
git clone https://github.com/user/codesearch.git
cd codesearch
make build

# Index a directory
./bin/codesearch index ~/projects/myapp

# Search for a pattern
./bin/codesearch search "func main"

# Search with regex
./bin/codesearch search "func\s+\w+Handler"

# Filter by language
./bin/codesearch search "import" --lang=go

# Show index stats
./bin/codesearch info
```

### Using Docker

```bash
# Build the image
docker build -t codesearch .

# Index a local directory
docker run --rm -v /path/to/code:/data codesearch index /data

# Search
docker run --rm -v /path/to/code:/data codesearch search "pattern"
```

## Architecture

CodeSearch follows a **3-phase search pipeline**:

```
┌─────────┐     ┌──────────────┐     ┌─────────────────┐     ┌──────────┐
│  Query  │────▶│ Query Planner│────▶│ Trigram Filter   │────▶│ Parallel │
│  Input  │     │ regex → tri  │     │ posting intersect│     │ Verify   │
└─────────┘     └──────────────┘     └─────────────────┘     └──────────┘
                     │                       │                      │
                     │                       │                      │
                     ▼                       ▼                      ▼
                Extract trigrams       Narrow candidates      Full regex match
                from pattern           via inverted index     on candidate files
```

### Component Diagram

```mermaid
graph TB
    subgraph CLI["CLI Layer"]
        IC["index"]
        SC["search"]
        INF["info"]
    end

    subgraph SE["Search Engine"]
        QP["Query Planner"]
        EX["Executor"]
    end

    subgraph IX["Trigram Index"]
        BLD["Builder"]
        IDX["Index"]
        COD["Codec"]
    end

    subgraph LN["Lang"]
        LD["Detector"]
    end

    IC --> BLD
    BLD --> LD
    BLD --> IDX
    IDX --> COD
    SC --> QP
    QP --> EX
    EX --> IDX
    INF --> IDX
```

### How Trigram Indexing Works

1. **Extract**: Every file is scanned for overlapping 3-byte sequences (trigrams). `"fmt.Println"` produces: `fmt`, `mt.`, `t.P`, `.Pr`, `Pri`, `rin`, `int`, `ntl`, `tln`.

2. **Index**: Each trigram maps to a sorted list of `(fileID, offsets)` — the **posting list**. Offsets are delta-encoded with varints for compact storage.

3. **Query**: A search pattern is decomposed into its constituent trigrams. Posting lists are intersected (AND) or unioned (OR) to narrow candidate files.

4. **Verify**: Only candidate files are read from disk and matched against the full regex — dramatically reducing I/O.

### Index Binary Format

```
┌──────────────────────────────────────┐
│ Header: "CSRH" + version (uint32)   │
├──────────────────────────────────────┤
│ Build Duration (int64 nanos)         │
├──────────────────────────────────────┤
│ File Table                           │
│   numFiles (uint32)                  │
│   for each: path, lang, size, mtime │
├──────────────────────────────────────┤
│ Posting Table                        │
│   numTrigrams (uint32)               │
│   for each trigram:                  │
│     trigram (uint32)                 │
│     entries: fileID + varint offsets │
└──────────────────────────────────────┘
```

## Benchmarks

All benchmarks run on synthetic Go code corpus (see `benchmarks/bench_test.go`).

```bash
# Run benchmarks
make bench
```

| Benchmark | Corpus | Metric |
|-----------|--------|--------|
| Trigram Extraction | 1 MB | ~500 MB/s throughput |
| Index Build (100 files) | 5K lines | ~2,000 files/sec |
| Index Build (1000 files) | 100K lines | ~1,500 files/sec |
| Search (literal) | 500 files | < 1 ms |
| Search (simple regex) | 500 files | < 5 ms |
| Search (complex regex) | 500 files | < 10 ms |
| Posting Intersect | 10K entries | < 100 μs |

> **Note**: Actual numbers depend on hardware. Run `make bench` to get results for your machine.

## CLI Reference

### `codesearch index <directory>`

Build a trigram index for a directory tree.

```
Flags:
  -e, --exclude strings   Glob patterns to exclude
  -l, --lang string       Only index files of this language
      --workers int       Number of parallel workers (0 = auto)
      --index-path string Path to index file (default ".codesearch.idx")
```

### `codesearch search <pattern>`

Search the index for a pattern (literal or regex).

```
Flags:
  -l, --lang string       Filter results by language
  -m, --max-results int   Maximum results (0 = unlimited)
  -C, --context int       Context lines around matches
      --no-color          Disable color output
      --workers int       Number of parallel workers (0 = auto)
```

### `codesearch info`

Display index statistics with language breakdown.

## Comparison

| Feature | `grep -r` | `ripgrep` | `Zoekt` | **CodeSearch** |
|---------|-----------|-----------|---------|----------------|
| Trigram index | ❌ | ❌ | ✅ | ✅ |
| Regex support | ✅ | ✅ | ✅ | ✅ |
| Language filter | ❌ | ✅ | ✅ | ✅ |
| Parallel search | ❌ | ✅ | ✅ | ✅ |
| Pre-built index | ❌ | ❌ | ✅ | ✅ |
| Binary format | N/A | N/A | ✅ | ✅ |
| Docker image | N/A | N/A | ✅ | ✅ (~15 MB) |
| Incremental index | N/A | N/A | ✅ | 🔜 Roadmap |
| Web UI | N/A | N/A | ✅ | 🔜 Roadmap |

## Project Structure

```
CodeSerch/
├── cmd/codesearch/          # CLI entry point (Cobra)
│   ├── main.go              # Root command + global flags
│   ├── index_cmd.go         # 'index' subcommand
│   ├── search_cmd.go        # 'search' subcommand
│   └── info_cmd.go          # 'info' subcommand
├── pkg/
│   ├── index/               # Trigram index engine
│   │   ├── trigram.go       # Trigram type + extraction
│   │   ├── posting.go       # Posting lists + merge ops
│   │   ├── index.go         # In-memory index
│   │   ├── builder.go       # Parallel index builder
│   │   └── codec.go         # Binary serialization
│   ├── search/              # Search engine
│   │   ├── query.go         # Regex → trigram planner
│   │   └── engine.go        # Parallel search executor
│   └── lang/                # Language detection
│       └── detect.go        # Extension-based detection
├── benchmarks/              # Performance benchmarks
│   └── bench_test.go        # Synthetic corpus benchmarks
├── docs/                    # Documentation
│   ├── ARCHITECTURE.md      # Deep-dive technical docs
│   ├── ROADMAP.md           # Feature roadmap
│   └── ISSUES.md            # Known issues
├── Dockerfile               # Multi-stage Docker build
├── Makefile                 # Build, test, bench, lint
├── go.mod                   # Go module
└── README.md                # This file
```

## Development

```bash
# Run all tests
make test

# Run benchmarks
make bench

# Static analysis
make lint

# Build Docker image
make docker

# Clean build artifacts
make clean
```

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.

## License

MIT License — see [LICENSE](LICENSE).
