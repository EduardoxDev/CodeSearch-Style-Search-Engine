package index

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"github.com/user/codesearch/pkg/lang"
)

// Builder accumulates files and their trigrams to produce an Index.
type Builder struct {
	mu         sync.Mutex
	index      *Index
	workers    int
	excludes   []string
	langFilter string
}

// BuilderOption configures the Builder.
type BuilderOption func(*Builder)

// WithWorkers sets the number of parallel workers for indexing.
func WithWorkers(n int) BuilderOption {
	return func(b *Builder) {
		if n > 0 {
			b.workers = n
		}
	}
}

// WithExcludes sets glob patterns to exclude from indexing.
func WithExcludes(patterns []string) BuilderOption {
	return func(b *Builder) {
		b.excludes = patterns
	}
}

// WithLanguageFilter restricts indexing to a specific language.
func WithLanguageFilter(language string) BuilderOption {
	return func(b *Builder) {
		b.langFilter = language
	}
}

// NewBuilder creates a new index Builder with the given options.
func NewBuilder(opts ...BuilderOption) *Builder {
	b := &Builder{
		index:   NewIndex(),
		workers: runtime.NumCPU(),
	}
	for _, opt := range opts {
		opt(b)
	}
	return b
}

// fileJob represents a file to be indexed.
type fileJob struct {
	path string
	info fs.FileInfo
}

// BuildFromDirectory walks the given directory, indexes all eligible files in
// parallel, and returns the completed Index.
func (b *Builder) BuildFromDirectory(root string) (*Index, error) {
	start := time.Now()

	// Collect files.
	jobs := make(chan fileJob, b.workers*4)
	var walkErr error
	go func() {
		defer close(jobs)
		walkErr = filepath.Walk(root, func(path string, info fs.FileInfo, err error) error {
			if err != nil {
				return nil // skip files we can't access
			}

			// Skip directories that match exclude patterns.
			if info.IsDir() {
				name := info.Name()
				// Always skip hidden directories and common non-code directories.
				if name != "." && (name[0] == '.' || name == "node_modules" || name == "vendor" || name == "__pycache__") {
					return filepath.SkipDir
				}
				for _, pattern := range b.excludes {
					if matched, _ := filepath.Match(pattern, name); matched {
						return filepath.SkipDir
					}
				}
				return nil
			}

			// Skip non-regular files.
			if !info.Mode().IsRegular() {
				return nil
			}

			// Skip files that match exclude patterns.
			for _, pattern := range b.excludes {
				if matched, _ := filepath.Match(pattern, info.Name()); matched {
					return nil
				}
			}

			// Language filter.
			if b.langFilter != "" {
				detected := lang.Detect(info.Name())
				if detected != b.langFilter {
					return nil
				}
			}

			// Skip very large files (> 10 MB).
			if info.Size() > 10*1024*1024 {
				return nil
			}

			jobs <- fileJob{path: path, info: info}
			return nil
		})
	}()

	// Process files in parallel.
	var wg sync.WaitGroup
	var totalBytes atomic.Int64
	var fileCount atomic.Int32

	for i := 0; i < b.workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for job := range jobs {
				if err := b.processFile(job); err != nil {
					// Log and continue — don't fail the whole index.
					fmt.Fprintf(os.Stderr, "warning: skipping %s: %v\n", job.path, err)
					continue
				}
				totalBytes.Add(job.info.Size())
				fileCount.Add(1)
			}
		}()
	}

	wg.Wait()
	if walkErr != nil {
		return nil, fmt.Errorf("walk error: %w", walkErr)
	}

	b.index.Stats.TotalFiles = int(fileCount.Load())
	b.index.Stats.TotalTrigrams = len(b.index.Postings)
	b.index.Stats.TotalBytes = totalBytes.Load()
	b.index.Stats.BuildDuration = time.Since(start)

	return b.index, nil
}

// processFile reads a single file, extracts trigrams, and adds them to the index.
func (b *Builder) processFile(job fileJob) error {
	data, err := os.ReadFile(job.path)
	if err != nil {
		return err
	}

	// Skip binary files: if we find a null byte in the first 8KB, it's binary.
	checkLen := len(data)
	if checkLen > 8192 {
		checkLen = 8192
	}
	for i := 0; i < checkLen; i++ {
		if data[i] == 0 {
			return nil // binary file, skip silently
		}
	}

	language := lang.Detect(job.path)
	trigrams := ExtractTrigramsWithPositions(data)
	if len(trigrams) == 0 {
		return nil
	}

	b.mu.Lock()
	defer b.mu.Unlock()

	fileID := uint32(len(b.index.Files))
	b.index.Files = append(b.index.Files, FileMeta{
		Path:     job.path,
		Language: language,
		Size:     job.info.Size(),
		ModTime:  job.info.ModTime(),
	})

	for t, offsets := range trigrams {
		b.index.Postings[t] = append(b.index.Postings[t], &PostingEntry{
			FileID:  fileID,
			Offsets: offsets,
		})
	}

	b.index.Stats.Languages[language]++

	return nil
}

// AddFile manually adds a single file's data to the index. This is useful for
// testing or incremental updates.
func (b *Builder) AddFile(path string, data []byte, language string) {
	trigrams := ExtractTrigramsWithPositions(data)
	if len(trigrams) == 0 {
		return
	}

	b.mu.Lock()
	defer b.mu.Unlock()

	fileID := uint32(len(b.index.Files))
	b.index.Files = append(b.index.Files, FileMeta{
		Path:     path,
		Language: language,
		Size:     int64(len(data)),
		ModTime:  time.Now(),
	})

	for t, offsets := range trigrams {
		b.index.Postings[t] = append(b.index.Postings[t], &PostingEntry{
			FileID:  fileID,
			Offsets: offsets,
		})
	}

	b.index.Stats.Languages[language]++
	b.index.Stats.TotalFiles++
}

// Build finalises and returns the current Index.
func (b *Builder) Build() *Index {
	b.index.Stats.TotalTrigrams = len(b.index.Postings)
	return b.index
}
