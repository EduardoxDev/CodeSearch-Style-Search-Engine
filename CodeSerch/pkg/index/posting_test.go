package index

import (
	"testing"
)

func makePostingList(fileIDs ...uint32) PostingList {
	pl := make(PostingList, len(fileIDs))
	for i, id := range fileIDs {
		pl[i] = &PostingEntry{
			FileID:  id,
			Offsets: []uint32{uint32(i * 10)},
		}
	}
	return pl
}

func postingFileIDs(pl PostingList) []uint32 {
	ids := make([]uint32, len(pl))
	for i, e := range pl {
		ids[i] = e.FileID
	}
	return ids
}

func TestIntersect(t *testing.T) {
	tests := []struct {
		name string
		a, b PostingList
		want []uint32
	}{
		{"both_empty", nil, nil, nil},
		{"a_empty", nil, makePostingList(1, 2, 3), nil},
		{"b_empty", makePostingList(1, 2, 3), nil, nil},
		{"no_overlap", makePostingList(1, 3, 5), makePostingList(2, 4, 6), nil},
		{"full_overlap", makePostingList(1, 2, 3), makePostingList(1, 2, 3), []uint32{1, 2, 3}},
		{"partial_overlap", makePostingList(1, 2, 3, 4), makePostingList(2, 4, 6), []uint32{2, 4}},
		{"single_match", makePostingList(5), makePostingList(5), []uint32{5}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Intersect(tt.a, tt.b)
			got := postingFileIDs(result)

			if len(got) != len(tt.want) {
				t.Fatalf("Intersect: got %v, want %v", got, tt.want)
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("Intersect[%d] = %d, want %d", i, got[i], tt.want[i])
				}
			}
		})
	}
}

func TestUnion(t *testing.T) {
	tests := []struct {
		name string
		a, b PostingList
		want []uint32
	}{
		{"both_empty", nil, nil, nil},
		{"a_empty", nil, makePostingList(1, 2), []uint32{1, 2}},
		{"b_empty", makePostingList(1, 2), nil, []uint32{1, 2}},
		{"no_overlap", makePostingList(1, 3), makePostingList(2, 4), []uint32{1, 2, 3, 4}},
		{"full_overlap", makePostingList(1, 2), makePostingList(1, 2), []uint32{1, 2}},
		{"interleaved", makePostingList(1, 3, 5), makePostingList(2, 4, 6), []uint32{1, 2, 3, 4, 5, 6}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Union(tt.a, tt.b)
			got := postingFileIDs(result)

			if len(got) != len(tt.want) {
				t.Fatalf("Union: got %v, want %v", got, tt.want)
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("Union[%d] = %d, want %d", i, got[i], tt.want[i])
				}
			}
		})
	}
}

func TestMergeUint32(t *testing.T) {
	got := mergeUint32([]uint32{1, 3, 5}, []uint32{2, 3, 6})
	want := []uint32{1, 2, 3, 5, 6}
	if len(got) != len(want) {
		t.Fatalf("mergeUint32 got %v, want %v", got, want)
	}
	for i := range got {
		if got[i] != want[i] {
			t.Errorf("mergeUint32[%d] = %d, want %d", i, got[i], want[i])
		}
	}
}
