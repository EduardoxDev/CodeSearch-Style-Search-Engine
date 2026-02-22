package search

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"regexp"
	"runtime"
	"strings"
	"sync"

	"github.com/user/codesearch/pkg/index"
)

// Result represents a single search match.
type Result struct {
	File     string   // Absolute file path.
	Line     int      // 1-based line number.
	Col      int      // 1-based column number.
	Match    string   // The matched text.
	LineText string   // Full line containing the match.
	Context  []string // Surrounding context lines (before and after).
	Language string   // Detected language of the file.
}

// SearchOpts configures search behaviour.
type SearchOpts struct {
	// Language restricts results to files of this language (empty = all).
	Language string
	// MaxResults caps the number of results returned (0 = unlimited).
	MaxResults int
	// ContextLines is the number of lines to include above and below each match.
	ContextLines int
	// Workers is the number of parallel verification goroutines.
	Workers int
}

// Engine executes searches against a trigram index.
type Engine struct {
	idx *index.Index
}

// NewEngine creates a search Engine backed by the given Index.
func NewEngine(idx *index.Index) *Engine {
	return &Engine{idx: idx}
}

// Search finds all matches for the given pattern in the indexed files.
//
// The search proceeds in three phases:
//  1. Plan: extract trigrams from the pattern.
//  2. Filter: intersect/union posting lists to get candidate file IDs.
//  3. Verify: read each candidate file and run the full regex (or literal
//     match) in parallel across a worker pool.
func (e *Engine) Search(pattern string, opts SearchOpts) ([]Result, error) {
	if opts.Workers <= 0 {
		opts.Workers = runtime.NumCPU()
	}

	// Phase 1: Plan the query.
	plan, err := PlanQuery(pattern)
	if err != nil {
		return nil, fmt.Errorf("invalid pattern: %w", err)
	}

	// Phase 2: Filter using the trigram index.
	candidateIDs := e.idx.Search(plan.Trigrams, plan.Op)

	// Apply language filter.
	if opts.Language != "" {
		filtered := make([]uint32, 0, len(candidateIDs))
		lang := strings.ToLower(opts.Language)
		for _, id := range candidateIDs {
			meta := e.idx.FileMetaByID(id)
			if strings.ToLower(meta.Language) == lang {
				filtered = append(filtered, id)
			}
		}
		candidateIDs = filtered
	}

	// Phase 3: Parallel verification.
	var re *regexp.Regexp
	if plan.IsRegex {
		re, err = regexp.Compile(pattern)
		if err != nil {
			return nil, fmt.Errorf("compile regex: %w", err)
		}
	}

	type fileJob struct {
		fileID uint32
		meta   index.FileMeta
	}

	jobs := make(chan fileJob, opts.Workers*2)
	resultsCh := make(chan []Result, opts.Workers)

	var wg sync.WaitGroup
	for i := 0; i < opts.Workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var localResults []Result
			for job := range jobs {
				matches := e.verifyFile(job.meta, plan, re, opts.ContextLines)
				localResults = append(localResults, matches...)
			}
			if len(localResults) > 0 {
				resultsCh <- localResults
			}
		}()
	}

	// Feed jobs.
	go func() {
		for _, id := range candidateIDs {
			meta := e.idx.FileMetaByID(id)
			jobs <- fileJob{fileID: id, meta: meta}
		}
		close(jobs)
	}()

	// Wait and collect.
	go func() {
		wg.Wait()
		close(resultsCh)
	}()

	var allResults []Result
	for batch := range resultsCh {
		allResults = append(allResults, batch...)
		if opts.MaxResults > 0 && len(allResults) >= opts.MaxResults {
			allResults = allResults[:opts.MaxResults]
			break
		}
	}

	return allResults, nil
}

// verifyFile reads a file and returns all matches within it.
func (e *Engine) verifyFile(meta index.FileMeta, plan *QueryPlan, re *regexp.Regexp, contextLines int) []Result {
	data, err := os.ReadFile(meta.Path)
	if err != nil {
		return nil
	}

	var results []Result
	lines := splitLines(data)

	for lineIdx, line := range lines {
		var matches [][]int

		if plan.IsLiteral {
			// Fast path: literal substring search.
			text := string(line)
			searchIn := text
			offset := 0
			for {
				idx := strings.Index(searchIn, plan.Pattern)
				if idx < 0 {
					break
				}
				matches = append(matches, []int{offset + idx, offset + idx + len(plan.Pattern)})
				offset += idx + len(plan.Pattern)
				searchIn = searchIn[idx+len(plan.Pattern):]
			}
		} else if re != nil {
			matches = re.FindAllIndex(line, -1)
		}

		for _, m := range matches {
			ctx := getContext(lines, lineIdx, contextLines)
			results = append(results, Result{
				File:     meta.Path,
				Line:     lineIdx + 1,
				Col:      m[0] + 1,
				Match:    string(line[m[0]:m[1]]),
				LineText: string(line),
				Context:  ctx,
				Language: meta.Language,
			})
		}
	}

	return results
}

// splitLines splits data into lines without allocating new strings.
func splitLines(data []byte) [][]byte {
	var lines [][]byte
	scanner := bufio.NewScanner(bytes.NewReader(data))
	for scanner.Scan() {
		line := make([]byte, len(scanner.Bytes()))
		copy(line, scanner.Bytes())
		lines = append(lines, line)
	}
	return lines
}

// getContext returns surrounding lines for a match.
func getContext(lines [][]byte, lineIdx, contextLines int) []string {
	if contextLines <= 0 {
		return nil
	}

	start := lineIdx - contextLines
	if start < 0 {
		start = 0
	}
	end := lineIdx + contextLines + 1
	if end > len(lines) {
		end = len(lines)
	}

	ctx := make([]string, 0, end-start)
	for i := start; i < end; i++ {
		if i == lineIdx {
			continue // skip the match line itself
		}
		ctx = append(ctx, string(lines[i]))
	}
	return ctx
}

// FormatResult formats a Result as a grep-like string.
func FormatResult(r Result) string {
	return fmt.Sprintf("%s:%d:%d: %s", r.File, r.Line, r.Col, strings.TrimRight(r.LineText, "\r\n"))
}

// FormatResultWithColor formats a Result with ANSI color highlighting.
func FormatResultWithColor(r Result) string {
	const (
		colorReset = "\033[0m"
		colorFile  = "\033[35m"   // magenta
		colorLine  = "\033[32m"   // green
		colorMatch = "\033[1;31m" // bold red
		colorSep   = "\033[36m"   // cyan
	)

	line := strings.TrimRight(r.LineText, "\r\n")

	// Highlight the match within the line.
	highlighted := strings.Replace(line, r.Match,
		colorMatch+r.Match+colorReset, 1)

	return fmt.Sprintf("%s%s%s%s:%s%s%d%s %s",
		colorFile, r.File, colorReset,
		colorSep, colorReset,
		colorLine, r.Line, colorReset,
		highlighted,
	)
}
