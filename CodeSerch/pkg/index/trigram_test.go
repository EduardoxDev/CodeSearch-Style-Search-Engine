package index

import (
	"testing"
)

func TestMakeTrigram(t *testing.T) {
	tests := []struct {
		name       string
		b0, b1, b2 byte
		want       Trigram
	}{
		{"abc", 'a', 'b', 'c', Trigram(0x616263)},
		{"ABC", 'A', 'B', 'C', Trigram(0x414243)},
		{"zeros", 0, 0, 0, Trigram(0)},
		{"max", 0xFF, 0xFF, 0xFF, Trigram(0xFFFFFF)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := MakeTrigram(tt.b0, tt.b1, tt.b2)
			if got != tt.want {
				t.Errorf("MakeTrigram(%q, %q, %q) = %d, want %d", tt.b0, tt.b1, tt.b2, got, tt.want)
			}
		})
	}
}

func TestTrigramBytes(t *testing.T) {
	tri := MakeTrigram('x', 'y', 'z')
	b0, b1, b2 := tri.Bytes()
	if b0 != 'x' || b1 != 'y' || b2 != 'z' {
		t.Errorf("Bytes() = (%q, %q, %q), want ('x', 'y', 'z')", b0, b1, b2)
	}
}

func TestTrigramString(t *testing.T) {
	tri := MakeTrigram('f', 'o', 'o')
	if tri.String() != "foo" {
		t.Errorf("String() = %q, want %q", tri.String(), "foo")
	}
}

func TestExtractTrigrams(t *testing.T) {
	tests := []struct {
		name  string
		input string
		count int // expected number of unique trigrams
	}{
		{"empty", "", 0},
		{"one_byte", "a", 0},
		{"two_bytes", "ab", 0},
		{"three_bytes", "abc", 1},
		{"four_bytes", "abcd", 2},
		{"repeated", "aaa", 1},
		{"hello_world", "hello world", 9},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			trigrams := ExtractTrigrams([]byte(tt.input))
			if len(trigrams) != tt.count {
				t.Errorf("ExtractTrigrams(%q) returned %d trigrams, want %d",
					tt.input, len(trigrams), tt.count)
			}

			// Verify sorted order.
			for i := 1; i < len(trigrams); i++ {
				if trigrams[i] <= trigrams[i-1] {
					t.Errorf("trigrams not sorted at index %d: %d <= %d",
						i, trigrams[i], trigrams[i-1])
				}
			}
		})
	}
}

func TestExtractTrigramsWithPositions(t *testing.T) {
	data := []byte("abcabc")
	result := ExtractTrigramsWithPositions(data)

	// "abc" should appear at positions 0 and 3.
	abc := MakeTrigram('a', 'b', 'c')
	if offsets, ok := result[abc]; !ok {
		t.Error("expected trigram 'abc' not found")
	} else if len(offsets) != 2 {
		t.Errorf("expected 2 offsets for 'abc', got %d", len(offsets))
	} else if offsets[0] != 0 || offsets[1] != 3 {
		t.Errorf("offsets for 'abc' = %v, want [0, 3]", offsets)
	}
}

func TestExtractTrigramsUnicode(t *testing.T) {
	// Unicode multi-byte characters should produce valid trigrams.
	data := []byte("résumé")
	trigrams := ExtractTrigrams(data)
	if len(trigrams) == 0 {
		t.Error("expected trigrams from unicode input")
	}
}

func TestSortTrigramsSmall(t *testing.T) {
	ts := []Trigram{3, 1, 4, 1, 5, 9, 2, 6}
	sortTrigrams(ts)
	for i := 1; i < len(ts); i++ {
		if ts[i] < ts[i-1] {
			t.Errorf("not sorted at index %d: %d < %d", i, ts[i], ts[i-1])
		}
	}
}

func TestSortTrigramsLarge(t *testing.T) {
	// Force radix sort path (> 32 elements).
	ts := make([]Trigram, 100)
	for i := range ts {
		ts[i] = Trigram(100 - i) // reverse order
	}
	sortTrigrams(ts)
	for i := 1; i < len(ts); i++ {
		if ts[i] < ts[i-1] {
			t.Errorf("not sorted at index %d: %d < %d", i, ts[i], ts[i-1])
		}
	}
}
