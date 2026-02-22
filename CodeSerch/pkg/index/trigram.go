// Package index implements a trigram-based inverted index for fast code search.
//
// A trigram is every overlapping 3-byte sequence in a document. The index maps
// each unique trigram to a sorted posting list of (fileID, offsets) pairs.
// At query time, posting lists are intersected/unioned to narrow candidate
// files before full regex verification.
package index

// Trigram represents a 3-byte sequence packed into a uint32.
// Only the lower 24 bits are used: byte0<<16 | byte1<<8 | byte2.
type Trigram uint32

// MakeTrigram packs three bytes into a Trigram.
func MakeTrigram(b0, b1, b2 byte) Trigram {
	return Trigram(uint32(b0)<<16 | uint32(b1)<<8 | uint32(b2))
}

// Bytes unpacks a Trigram into its three constituent bytes.
func (t Trigram) Bytes() (byte, byte, byte) {
	return byte(t >> 16), byte(t >> 8), byte(t)
}

// String returns the trigram as a 3-character string.
func (t Trigram) String() string {
	b0, b1, b2 := t.Bytes()
	return string([]byte{b0, b1, b2})
}

// ExtractTrigrams returns all unique trigrams from data, sorted ascending.
func ExtractTrigrams(data []byte) []Trigram {
	if len(data) < 3 {
		return nil
	}

	seen := make(map[Trigram]struct{}, len(data))
	for i := 0; i <= len(data)-3; i++ {
		t := MakeTrigram(data[i], data[i+1], data[i+2])
		seen[t] = struct{}{}
	}

	trigrams := make([]Trigram, 0, len(seen))
	for t := range seen {
		trigrams = append(trigrams, t)
	}
	sortTrigrams(trigrams)
	return trigrams
}

// ExtractTrigramsWithPositions returns a map of trigram → byte offsets.
func ExtractTrigramsWithPositions(data []byte) map[Trigram][]uint32 {
	if len(data) < 3 {
		return nil
	}

	result := make(map[Trigram][]uint32, len(data)/2)
	for i := 0; i <= len(data)-3; i++ {
		t := MakeTrigram(data[i], data[i+1], data[i+2])
		result[t] = append(result[t], uint32(i))
	}
	return result
}

// sortTrigrams sorts a trigram slice in ascending order using radix sort
// for O(n) performance on large inputs.
func sortTrigrams(ts []Trigram) {
	if len(ts) <= 1 {
		return
	}
	// Use insertion sort for small slices.
	if len(ts) <= 32 {
		for i := 1; i < len(ts); i++ {
			key := ts[i]
			j := i - 1
			for j >= 0 && ts[j] > key {
				ts[j+1] = ts[j]
				j--
			}
			ts[j+1] = key
		}
		return
	}
	// Radix sort for large slices — 3 passes over 8-bit digits.
	aux := make([]Trigram, len(ts))
	for shift := uint(0); shift < 24; shift += 8 {
		var count [256]int
		for _, t := range ts {
			digit := (t >> shift) & 0xFF
			count[digit]++
		}
		var offset [256]int
		for i := 1; i < 256; i++ {
			offset[i] = offset[i-1] + count[i-1]
		}
		for _, t := range ts {
			digit := (t >> shift) & 0xFF
			aux[offset[digit]] = t
			offset[digit]++
		}
		copy(ts, aux)
	}
}
