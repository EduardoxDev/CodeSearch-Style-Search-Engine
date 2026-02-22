package main

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/spf13/cobra"

	"github.com/user/codesearch/pkg/index"
)

func infoCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "info",
		Short: "Display index statistics",
		Long:  `Shows detailed statistics about the current search index.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			f, err := os.Open(indexPath)
			if err != nil {
				return fmt.Errorf("cannot open index (run 'codesearch index' first): %w", err)
			}
			defer f.Close()

			idx, err := index.Decode(f)
			if err != nil {
				return fmt.Errorf("read index: %w", err)
			}

			// Get index file size.
			stat, _ := os.Stat(indexPath)
			var idxSize int64
			if stat != nil {
				idxSize = stat.Size()
			}

			fmt.Println("╔══════════════════════════════════════╗")
			fmt.Println("║       CodeSearch Index Info          ║")
			fmt.Println("╠══════════════════════════════════════╣")
			fmt.Printf("║  Files:       %-22d ║\n", idx.Stats.TotalFiles)
			fmt.Printf("║  Trigrams:    %-22d ║\n", idx.Stats.TotalTrigrams)
			fmt.Printf("║  Source size: %-22s ║\n", formatBytes(idx.Stats.TotalBytes))
			fmt.Printf("║  Index size:  %-22s ║\n", formatBytes(idxSize))
			fmt.Printf("║  Build time:  %-22s ║\n", idx.Stats.BuildDuration.String())
			fmt.Println("╠══════════════════════════════════════╣")
			fmt.Println("║  Language Breakdown:                 ║")

			// Sort languages by count (descending).
			type langCount struct {
				lang  string
				count int
			}
			var langs []langCount
			for lang, count := range idx.Stats.Languages {
				if lang == "" {
					lang = "Unknown"
				}
				langs = append(langs, langCount{lang, count})
			}
			sort.Slice(langs, func(i, j int) bool {
				return langs[i].count > langs[j].count
			})

			for _, lc := range langs {
				bar := strings.Repeat("█", min(lc.count, 20))
				fmt.Printf("║  %-12s %4d %s\n", lc.lang, lc.count, bar)
			}

			fmt.Println("╚══════════════════════════════════════╝")

			return nil
		},
	}

	return cmd
}
