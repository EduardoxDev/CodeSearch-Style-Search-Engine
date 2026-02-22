package search

import (
	"regexp/syntax"
	"strings"

	"github.com/user/codesearch/pkg/index"
)

// QueryPlan describes how to search the index for a given pattern.
type QueryPlan struct {
	// Trigrams are the trigrams extracted from the pattern that must appear
	// in candidate files.
	Trigrams []index.Trigram

	// Op is how to combine trigram posting lists (AND for literals, OR for
	// alternations).
	Op index.QueryOp

	// Pattern is the original search pattern.
	Pattern string

	// IsLiteral is true if the pattern contains no regex metacharacters,
	// enabling a fast path that skips the regex engine entirely.
	IsLiteral bool

	// IsRegex is true if the pattern was parsed as a regex.
	IsRegex bool
}

// PlanQuery analyzes a search pattern and produces a QueryPlan.
//
// For literal strings, we extract all overlapping trigrams and AND them.
// For regular expressions, we walk the syntax tree and extract required
// trigrams where possible. This follows the Google CodeSearch approach
// of using trigrams as a filter before full regex verification.
func PlanQuery(pattern string) (*QueryPlan, error) {
	plan := &QueryPlan{
		Pattern: pattern,
		Op:      index.OpAND,
	}

	// Try to detect if this is a literal string (no regex metacharacters).
	if isLiteral(pattern) {
		plan.IsLiteral = true
		plan.Trigrams = index.ExtractTrigrams([]byte(pattern))
		return plan, nil
	}

	// Parse as regex and extract trigrams from the AST.
	plan.IsRegex = true
	re, err := syntax.Parse(pattern, syntax.Perl)
	if err != nil {
		return nil, err
	}
	re = re.Simplify()

	trigrams, op := extractTrigramsFromRegex(re)
	plan.Trigrams = trigrams
	plan.Op = op

	return plan, nil
}

// isLiteral returns true if the pattern has no regex metacharacters.
func isLiteral(pattern string) bool {
	const metacharacters = `\.+*?()|[]{}^$`
	for _, c := range pattern {
		if strings.ContainsRune(metacharacters, c) {
			return false
		}
	}
	return true
}

// extractTrigramsFromRegex walks a regex syntax tree and extracts trigrams
// that must appear in any match. Returns the trigrams and the combination op.
func extractTrigramsFromRegex(re *syntax.Regexp) ([]index.Trigram, index.QueryOp) {
	switch re.Op {
	case syntax.OpLiteral:
		// Extract trigrams from the literal string in the regex.
		runes := re.Rune
		if len(runes) < 3 {
			return nil, index.OpAND
		}
		// Convert runes to bytes for trigram extraction.
		s := string(runes)
		return index.ExtractTrigrams([]byte(s)), index.OpAND

	case syntax.OpConcat:
		// Concatenation: collect literals and AND their trigrams.
		var allTrigrams []index.Trigram
		for _, sub := range re.Sub {
			t, _ := extractTrigramsFromRegex(sub)
			allTrigrams = append(allTrigrams, t...)
		}
		return dedupTrigrams(allTrigrams), index.OpAND

	case syntax.OpAlternate:
		// Alternation (|): OR the trigrams from each branch.
		if len(re.Sub) == 0 {
			return nil, index.OpOR
		}
		result, _ := extractTrigramsFromRegex(re.Sub[0])
		for _, sub := range re.Sub[1:] {
			t, _ := extractTrigramsFromRegex(sub)
			result = unionTrigrams(result, t)
		}
		return result, index.OpOR

	case syntax.OpCapture:
		// Unwrap capture groups.
		if len(re.Sub) == 1 {
			return extractTrigramsFromRegex(re.Sub[0])
		}
		return nil, index.OpAND

	case syntax.OpStar, syntax.OpPlus, syntax.OpQuest:
		// Quantifiers on a single sub-expression.
		if len(re.Sub) == 1 {
			// For +, the sub must appear at least once.
			if re.Op == syntax.OpPlus {
				return extractTrigramsFromRegex(re.Sub[0])
			}
		}
		return nil, index.OpAND

	default:
		// For any other regex op (char classes, dots, etc.), we cannot
		// extract useful trigrams.
		return nil, index.OpAND
	}
}

// dedupTrigrams removes duplicate trigrams and sorts the result.
func dedupTrigrams(ts []index.Trigram) []index.Trigram {
	if len(ts) == 0 {
		return nil
	}
	seen := make(map[index.Trigram]struct{}, len(ts))
	result := make([]index.Trigram, 0, len(ts))
	for _, t := range ts {
		if _, ok := seen[t]; !ok {
			seen[t] = struct{}{}
			result = append(result, t)
		}
	}
	return result
}

// unionTrigrams returns trigrams present in both a and b (for OR semantics,
// we need trigrams that are common to all branches to be useful as filters).
func unionTrigrams(a, b []index.Trigram) []index.Trigram {
	if len(a) == 0 || len(b) == 0 {
		return nil
	}
	set := make(map[index.Trigram]struct{}, len(a))
	for _, t := range a {
		set[t] = struct{}{}
	}
	var result []index.Trigram
	for _, t := range b {
		if _, ok := set[t]; ok {
			result = append(result, t)
		}
	}
	return result
}
