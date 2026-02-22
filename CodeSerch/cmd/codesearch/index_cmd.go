package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/user/codesearch/pkg/index"
)

func indexCmd() *cobra.Command {
	var (
		excludes []string
		language string
	)

	cmd := &cobra.Command{
		Use:   "index <directory>",
		Short: "Build a trigram index for a directory",
		Long: `Walks the directory tree, extracts trigrams from all source files,
and writes a binary index to disk. This index is used by the 'search' command
for fast regex queries.

Binary files, hidden directories, node_modules, and vendor directories are
automatically excluded.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			dir := args[0]

			// Validate directory exists.
			info, err := os.Stat(dir)
			if err != nil {
				return fmt.Errorf("cannot access directory: %w", err)
			}
			if !info.IsDir() {
				return fmt.Errorf("%s is not a directory", dir)
			}

			fmt.Printf("⚡ Indexing %s ...\n", dir)
			start := time.Now()

			// Build the index.
			opts := []index.BuilderOption{}
			if workers > 0 {
				opts = append(opts, index.WithWorkers(workers))
			}
			if len(excludes) > 0 {
				opts = append(opts, index.WithExcludes(excludes))
			}
			if language != "" {
				opts = append(opts, index.WithLanguageFilter(language))
			}

			builder := index.NewBuilder(opts...)
			idx, err := builder.BuildFromDirectory(dir)
			if err != nil {
				return fmt.Errorf("indexing failed: %w", err)
			}

			// Write the index to disk.
			f, err := os.Create(indexPath)
			if err != nil {
				return fmt.Errorf("create index file: %w", err)
			}
			defer f.Close()

			if err := index.Encode(idx, f); err != nil {
				return fmt.Errorf("write index: %w", err)
			}

			elapsed := time.Since(start)

			// Print summary.
			fmt.Println()
			fmt.Printf("✅ Index built successfully!\n")
			fmt.Printf("   Files:     %d\n", idx.Stats.TotalFiles)
			fmt.Printf("   Trigrams:  %d\n", idx.Stats.TotalTrigrams)
			fmt.Printf("   Size:      %s\n", formatBytes(idx.Stats.TotalBytes))
			fmt.Printf("   Duration:  %s\n", elapsed.Round(time.Millisecond))
			fmt.Printf("   Speed:     %.0f files/sec\n", float64(idx.Stats.TotalFiles)/elapsed.Seconds())
			fmt.Printf("   Index:     %s\n", indexPath)

			// Print language breakdown.
			if len(idx.Stats.Languages) > 0 {
				fmt.Printf("   Languages: ")
				langs := make([]string, 0, len(idx.Stats.Languages))
				for lang, count := range idx.Stats.Languages {
					if lang == "" || lang == "Unknown" {
						continue
					}
					langs = append(langs, fmt.Sprintf("%s(%d)", lang, count))
				}
				fmt.Println(strings.Join(langs, ", "))
			}

			return nil
		},
	}

	cmd.Flags().StringSliceVarP(&excludes, "exclude", "e", nil,
		"Glob patterns to exclude (can be specified multiple times)")
	cmd.Flags().StringVarP(&language, "lang", "l", "",
		"Only index files of this language")

	return cmd
}

// formatBytes formats a byte count into a human-readable string.
func formatBytes(b int64) string {
	const (
		KB = 1024
		MB = KB * 1024
		GB = MB * 1024
	)
	switch {
	case b >= GB:
		return fmt.Sprintf("%.2f GB", float64(b)/float64(GB))
	case b >= MB:
		return fmt.Sprintf("%.2f MB", float64(b)/float64(MB))
	case b >= KB:
		return fmt.Sprintf("%.2f KB", float64(b)/float64(KB))
	default:
		return fmt.Sprintf("%d B", b)
	}
}
