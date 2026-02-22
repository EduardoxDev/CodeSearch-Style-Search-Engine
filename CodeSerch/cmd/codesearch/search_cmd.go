package main

import (
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/user/codesearch/pkg/index"
	"github.com/user/codesearch/pkg/search"
)

func searchCmd() *cobra.Command {
	var (
		language     string
		maxResults   int
		contextLines int
		noColor      bool
	)

	cmd := &cobra.Command{
		Use:   "search <pattern>",
		Short: "Search the index for a pattern",
		Long: `Searches the trigram index for files matching the given pattern.
The pattern can be a literal string or a Go-compatible regular expression.

Results are displayed in a grep-like format with file path, line number,
and matching text. Matches are highlighted in color by default.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			pattern := args[0]

			// Load the index.
			f, err := os.Open(indexPath)
			if err != nil {
				return fmt.Errorf("cannot open index (run 'codesearch index' first): %w", err)
			}
			defer f.Close()

			start := time.Now()

			idx, err := index.Decode(f)
			if err != nil {
				return fmt.Errorf("read index: %w", err)
			}

			loadDuration := time.Since(start)

			// Execute the search.
			engine := search.NewEngine(idx)
			opts := search.SearchOpts{
				Language:     language,
				MaxResults:   maxResults,
				ContextLines: contextLines,
				Workers:      workers,
			}

			searchStart := time.Now()
			results, err := engine.Search(pattern, opts)
			if err != nil {
				return fmt.Errorf("search failed: %w", err)
			}
			searchDuration := time.Since(searchStart)

			// Display results.
			for _, r := range results {
				if noColor {
					fmt.Println(search.FormatResult(r))
				} else {
					fmt.Println(search.FormatResultWithColor(r))
				}

				// Print context if requested.
				if contextLines > 0 && len(r.Context) > 0 {
					for _, ctx := range r.Context {
						fmt.Printf("  %s\n", ctx)
					}
					fmt.Println()
				}
			}

			// Print summary to stderr so it doesn't interfere with piping.
			fmt.Fprintf(os.Stderr, "\n%d matches in %d files (index load: %s, search: %s)\n",
				len(results),
				countUniqueFiles(results),
				loadDuration.Round(time.Microsecond),
				searchDuration.Round(time.Microsecond),
			)

			return nil
		},
	}

	cmd.Flags().StringVarP(&language, "lang", "l", "",
		"Filter results to a specific language")
	cmd.Flags().IntVarP(&maxResults, "max-results", "m", 0,
		"Maximum number of results (0 = unlimited)")
	cmd.Flags().IntVarP(&contextLines, "context", "C", 0,
		"Number of context lines to show around matches")
	cmd.Flags().BoolVar(&noColor, "no-color", false,
		"Disable color output")

	return cmd
}

// countUniqueFiles returns the number of distinct files in the results.
func countUniqueFiles(results []search.Result) int {
	seen := make(map[string]struct{})
	for _, r := range results {
		seen[r.File] = struct{}{}
	}
	return len(seen)
}
