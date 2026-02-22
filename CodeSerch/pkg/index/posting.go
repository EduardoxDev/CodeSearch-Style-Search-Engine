package index

// PostingEntry represents a single file's posting data for one trigram.
type PostingEntry struct {
	FileID  uint32   // Unique file identifier.
	Offsets []uint32 // Byte offsets where the trigram occurs.
}

// PostingList is a sorted (by FileID) list of posting entries for a single trigram.
type PostingList []*PostingEntry

// PostingTable is the full inverted index: trigram → sorted posting list.
type PostingTable map[Trigram]PostingList

// Intersect returns posting entries whose FileIDs appear in both a and b.
// Both inputs must be sorted by FileID. The result is also sorted.
func Intersect(a, b PostingList) PostingList {
	if len(a) == 0 || len(b) == 0 {
		return nil
	}

	result := make(PostingList, 0, min(len(a), len(b)))
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		switch {
		case a[i].FileID < b[j].FileID:
			i++
		case a[i].FileID > b[j].FileID:
			j++
		default:
			// Merge offsets from both entries.
			merged := &PostingEntry{
				FileID:  a[i].FileID,
				Offsets: mergeUint32(a[i].Offsets, b[j].Offsets),
			}
			result = append(result, merged)
			i++
			j++
		}
	}
	return result
}

// Union returns posting entries whose FileIDs appear in either a or b.
// Both inputs must be sorted by FileID. The result is also sorted.
func Union(a, b PostingList) PostingList {
	if len(a) == 0 {
		return b
	}
	if len(b) == 0 {
		return a
	}

	result := make(PostingList, 0, len(a)+len(b))
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		switch {
		case a[i].FileID < b[j].FileID:
			result = append(result, a[i])
			i++
		case a[i].FileID > b[j].FileID:
			result = append(result, b[j])
			j++
		default:
			merged := &PostingEntry{
				FileID:  a[i].FileID,
				Offsets: mergeUint32(a[i].Offsets, b[j].Offsets),
			}
			result = append(result, merged)
			i++
			j++
		}
	}
	result = append(result, a[i:]...)
	result = append(result, b[j:]...)
	return result
}

// mergeUint32 merges two sorted uint32 slices, removing duplicates.
func mergeUint32(a, b []uint32) []uint32 {
	result := make([]uint32, 0, len(a)+len(b))
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		switch {
		case a[i] < b[j]:
			result = append(result, a[i])
			i++
		case a[i] > b[j]:
			result = append(result, b[j])
			j++
		default:
			result = append(result, a[i])
			i++
			j++
		}
	}
	result = append(result, a[i:]...)
	result = append(result, b[j:]...)
	return result
}
