package index

import (
	"time"
)

// QueryOp defines how multiple trigram posting lists should be combined.
type QueryOp int

const (
	// OpAND intersects posting lists — all trigrams must match.
	OpAND QueryOp = iota
	// OpOR unions posting lists — any trigram can match.
	OpOR
)

// FileMeta stores metadata for a single indexed file.
type FileMeta struct {
	Path     string
	Language string
	Size     int64
	ModTime  time.Time
}

// IndexStats holds summary statistics about the index.
type IndexStats struct {
	TotalFiles    int
	TotalTrigrams int
	TotalBytes    int64
	BuildDuration time.Duration
	Languages     map[string]int // language → file count
}

// Index is the in-memory trigram inverted index.
type Index struct {
	Postings PostingTable
	Files    []FileMeta
	Stats    IndexStats
}

// NewIndex creates an empty Index.
func NewIndex() *Index {
	return &Index{
		Postings: make(PostingTable),
		Files:    make([]FileMeta, 0),
		Stats: IndexStats{
			Languages: make(map[string]int),
		},
	}
}

// Search returns candidate file IDs by combining posting lists for the given
// trigrams using the specified operation.
func (idx *Index) Search(trigrams []Trigram, op QueryOp) []uint32 {
	if len(trigrams) == 0 {
		// No trigrams — return all file IDs.
		ids := make([]uint32, len(idx.Files))
		for i := range ids {
			ids[i] = uint32(i)
		}
		return ids
	}

	// Start with the first trigram's posting list.
	result := idx.Postings[trigrams[0]]

	for _, t := range trigrams[1:] {
		pl := idx.Postings[t]
		switch op {
		case OpAND:
			result = Intersect(result, pl)
		case OpOR:
			result = Union(result, pl)
		}
	}

	// Extract unique file IDs.
	ids := make([]uint32, len(result))
	for i, entry := range result {
		ids[i] = entry.FileID
	}
	return ids
}

// FileMetaByID returns metadata for the given file ID, or an empty FileMeta if
// the ID is out of range.
func (idx *Index) FileMetaByID(id uint32) FileMeta {
	if int(id) >= len(idx.Files) {
		return FileMeta{}
	}
	return idx.Files[id]
}

// FileCount returns the number of indexed files.
func (idx *Index) FileCount() int {
	return len(idx.Files)
}

// TrigramCount returns the number of unique trigrams in the index.
func (idx *Index) TrigramCount() int {
	return len(idx.Postings)
}
