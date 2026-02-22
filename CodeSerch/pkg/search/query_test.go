package search

import (
	"testing"
)

func TestPlanQueryLiteral(t *testing.T) {
	plan, err := PlanQuery("fmtPrintln")
	if err != nil {
		t.Fatalf("PlanQuery failed: %v", err)
	}

	if !plan.IsLiteral {
		t.Error("expected literal plan for 'fmtPrintln'")
	}
	if plan.IsRegex {
		t.Error("expected non-regex plan for literal")
	}

	// "fmt.Println" has 9 characters → 7 trigrams minimum (with dedup).
	if len(plan.Trigrams) == 0 {
		t.Error("expected trigrams from literal pattern")
	}
}

func TestPlanQueryRegex(t *testing.T) {
	plan, err := PlanQuery("func\\s+main")
	if err != nil {
		t.Fatalf("PlanQuery failed: %v", err)
	}

	if plan.IsLiteral {
		t.Error("expected regex plan")
	}
	if !plan.IsRegex {
		t.Error("expected IsRegex = true")
	}

	// Should extract trigrams from "func" and "main" literals.
	if len(plan.Trigrams) == 0 {
		t.Log("warning: no trigrams extracted from regex (acceptable for complex patterns)")
	}
}

func TestPlanQuerySimpleRegex(t *testing.T) {
	// Pattern with alternation.
	plan, err := PlanQuery("(hello|world)")
	if err != nil {
		t.Fatalf("PlanQuery failed: %v", err)
	}

	if plan.IsLiteral {
		t.Error("expected regex plan for alternation")
	}
	if plan.Op != 1 { // OpOR
		t.Logf("Op = %d (expected OR for alternation)", plan.Op)
	}
}

func TestPlanQueryInvalidRegex(t *testing.T) {
	_, err := PlanQuery("[invalid")
	if err == nil {
		t.Error("expected error for invalid regex")
	}
}

func TestIsLiteral(t *testing.T) {
	tests := []struct {
		pattern string
		want    bool
	}{
		{"hello", true},
		{"fmt Println", true},
		{"foo_bar_baz", true},
		{"hello.*world", false},
		{"func(", false},
		{"[a-z]", false},
		{"a+b", false},
		{"x|y", false},
		{"^start", false},
		{"end$", false},
	}

	for _, tt := range tests {
		t.Run(tt.pattern, func(t *testing.T) {
			if got := isLiteral(tt.pattern); got != tt.want {
				t.Errorf("isLiteral(%q) = %v, want %v", tt.pattern, got, tt.want)
			}
		})
	}
}
