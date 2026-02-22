// Package main is the entry point for the codesearch CLI tool.
package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// Version is set at build time via ldflags.
var Version = "dev"

var (
	indexPath string
	workers   int
)

func main() {
	rootCmd := &cobra.Command{
		Use:   "codesearch",
		Short: "Trigram-indexed local code search engine",
		Long: `CodeSearch is a fast, trigram-indexed search engine for local codebases.

It builds an inverted trigram index over your source files, then uses that
index to answer regex queries in milliseconds — even across millions of
lines of code.

Usage:
  codesearch index <directory>    Build a search index
  codesearch search <pattern>     Search the index
  codesearch info                 Show index statistics`,
		Version: Version,
	}

	// Global flags.
	rootCmd.PersistentFlags().StringVar(&indexPath, "index-path", ".codesearch.idx",
		"Path to the index file")
	rootCmd.PersistentFlags().IntVar(&workers, "workers", 0,
		"Number of parallel workers (0 = auto-detect)")

	// Add subcommands.
	rootCmd.AddCommand(indexCmd())
	rootCmd.AddCommand(searchCmd())
	rootCmd.AddCommand(infoCmd())

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
