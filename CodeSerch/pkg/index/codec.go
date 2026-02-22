package index

import (
	"encoding/binary"
	"fmt"
	"io"
	"time"
)

// Binary index format:
//
//   Header:
//     magic   [4]byte  = "CSRH"
//     version uint32   = 1
//
//   File Table:
//     numFiles uint32
//     for each file:
//       pathLen  uint16
//       path     [pathLen]byte
//       langLen  uint16
//       lang     [langLen]byte
//       size     int64
//       modTime  int64 (unix nano)
//
//   Posting Table:
//     numTrigrams uint32
//     for each trigram:
//       trigram   uint32
//       numEntries uint32
//       for each entry:
//         fileID     uint32
//         numOffsets uint32
//         offsets    [numOffsets]uint32 (varint-encoded deltas)

var magic = [4]byte{'C', 'S', 'R', 'H'}

const formatVersion uint32 = 1

// Encode serializes an Index to a binary format.
func Encode(idx *Index, w io.Writer) error {
	// ── Header ──
	if _, err := w.Write(magic[:]); err != nil {
		return fmt.Errorf("write magic: %w", err)
	}
	if err := binary.Write(w, binary.LittleEndian, formatVersion); err != nil {
		return fmt.Errorf("write version: %w", err)
	}

	// ── Stats ──
	if err := binary.Write(w, binary.LittleEndian, idx.Stats.BuildDuration.Nanoseconds()); err != nil {
		return fmt.Errorf("write build duration: %w", err)
	}

	// ── File Table ──
	numFiles := uint32(len(idx.Files))
	if err := binary.Write(w, binary.LittleEndian, numFiles); err != nil {
		return fmt.Errorf("write numFiles: %w", err)
	}
	for _, f := range idx.Files {
		if err := writeString(w, f.Path); err != nil {
			return fmt.Errorf("write file path: %w", err)
		}
		if err := writeString(w, f.Language); err != nil {
			return fmt.Errorf("write file lang: %w", err)
		}
		if err := binary.Write(w, binary.LittleEndian, f.Size); err != nil {
			return fmt.Errorf("write file size: %w", err)
		}
		if err := binary.Write(w, binary.LittleEndian, f.ModTime.UnixNano()); err != nil {
			return fmt.Errorf("write file modtime: %w", err)
		}
	}

	// ── Posting Table ──
	numTrigrams := uint32(len(idx.Postings))
	if err := binary.Write(w, binary.LittleEndian, numTrigrams); err != nil {
		return fmt.Errorf("write numTrigrams: %w", err)
	}

	for t, entries := range idx.Postings {
		if err := binary.Write(w, binary.LittleEndian, uint32(t)); err != nil {
			return fmt.Errorf("write trigram: %w", err)
		}
		numEntries := uint32(len(entries))
		if err := binary.Write(w, binary.LittleEndian, numEntries); err != nil {
			return fmt.Errorf("write numEntries: %w", err)
		}
		for _, entry := range entries {
			if err := binary.Write(w, binary.LittleEndian, entry.FileID); err != nil {
				return fmt.Errorf("write fileID: %w", err)
			}
			// Write offsets using delta encoding for compactness.
			numOffsets := uint32(len(entry.Offsets))
			if err := binary.Write(w, binary.LittleEndian, numOffsets); err != nil {
				return fmt.Errorf("write numOffsets: %w", err)
			}
			var prev uint32
			for _, off := range entry.Offsets {
				delta := off - prev
				if err := writeUvarint(w, uint64(delta)); err != nil {
					return fmt.Errorf("write offset delta: %w", err)
				}
				prev = off
			}
		}
	}

	return nil
}

// Decode deserializes an Index from a binary format.
func Decode(r io.Reader) (*Index, error) {
	// ── Header ──
	var hdr [4]byte
	if _, err := io.ReadFull(r, hdr[:]); err != nil {
		return nil, fmt.Errorf("read magic: %w", err)
	}
	if hdr != magic {
		return nil, fmt.Errorf("invalid magic: got %q, want %q", hdr, magic)
	}

	var version uint32
	if err := binary.Read(r, binary.LittleEndian, &version); err != nil {
		return nil, fmt.Errorf("read version: %w", err)
	}
	if version != formatVersion {
		return nil, fmt.Errorf("unsupported version: %d", version)
	}

	// ── Stats ──
	var buildNanos int64
	if err := binary.Read(r, binary.LittleEndian, &buildNanos); err != nil {
		return nil, fmt.Errorf("read build duration: %w", err)
	}

	// ── File Table ──
	var numFiles uint32
	if err := binary.Read(r, binary.LittleEndian, &numFiles); err != nil {
		return nil, fmt.Errorf("read numFiles: %w", err)
	}

	files := make([]FileMeta, numFiles)
	languages := make(map[string]int)
	var totalBytes int64

	for i := range files {
		path, err := readString(r)
		if err != nil {
			return nil, fmt.Errorf("read file path: %w", err)
		}
		language, err := readString(r)
		if err != nil {
			return nil, fmt.Errorf("read file lang: %w", err)
		}
		var size int64
		if err := binary.Read(r, binary.LittleEndian, &size); err != nil {
			return nil, fmt.Errorf("read file size: %w", err)
		}
		var modNanos int64
		if err := binary.Read(r, binary.LittleEndian, &modNanos); err != nil {
			return nil, fmt.Errorf("read file modtime: %w", err)
		}

		files[i] = FileMeta{
			Path:     path,
			Language: language,
			Size:     size,
			ModTime:  time.Unix(0, modNanos),
		}
		languages[language]++
		totalBytes += size
	}

	// ── Posting Table ──
	var numTrigrams uint32
	if err := binary.Read(r, binary.LittleEndian, &numTrigrams); err != nil {
		return nil, fmt.Errorf("read numTrigrams: %w", err)
	}

	postings := make(PostingTable, numTrigrams)
	for i := uint32(0); i < numTrigrams; i++ {
		var t uint32
		if err := binary.Read(r, binary.LittleEndian, &t); err != nil {
			return nil, fmt.Errorf("read trigram: %w", err)
		}
		var numEntries uint32
		if err := binary.Read(r, binary.LittleEndian, &numEntries); err != nil {
			return nil, fmt.Errorf("read numEntries: %w", err)
		}

		entries := make(PostingList, numEntries)
		for j := uint32(0); j < numEntries; j++ {
			var fileID uint32
			if err := binary.Read(r, binary.LittleEndian, &fileID); err != nil {
				return nil, fmt.Errorf("read fileID: %w", err)
			}
			var numOffsets uint32
			if err := binary.Read(r, binary.LittleEndian, &numOffsets); err != nil {
				return nil, fmt.Errorf("read numOffsets: %w", err)
			}
			offsets := make([]uint32, numOffsets)
			var prev uint32
			for k := uint32(0); k < numOffsets; k++ {
				delta, err := readUvarint(r)
				if err != nil {
					return nil, fmt.Errorf("read offset delta: %w", err)
				}
				prev += uint32(delta)
				offsets[k] = prev
			}
			entries[j] = &PostingEntry{
				FileID:  fileID,
				Offsets: offsets,
			}
		}
		postings[Trigram(t)] = entries
	}

	idx := &Index{
		Postings: postings,
		Files:    files,
		Stats: IndexStats{
			TotalFiles:    int(numFiles),
			TotalTrigrams: int(numTrigrams),
			TotalBytes:    totalBytes,
			BuildDuration: time.Duration(buildNanos),
			Languages:     languages,
		},
	}

	return idx, nil
}

// ── Helpers ──

func writeString(w io.Writer, s string) error {
	if err := binary.Write(w, binary.LittleEndian, uint16(len(s))); err != nil {
		return err
	}
	_, err := w.Write([]byte(s))
	return err
}

func readString(r io.Reader) (string, error) {
	var length uint16
	if err := binary.Read(r, binary.LittleEndian, &length); err != nil {
		return "", err
	}
	buf := make([]byte, length)
	if _, err := io.ReadFull(r, buf); err != nil {
		return "", err
	}
	return string(buf), nil
}

func writeUvarint(w io.Writer, x uint64) error {
	buf := make([]byte, binary.MaxVarintLen64)
	n := binary.PutUvarint(buf, x)
	_, err := w.Write(buf[:n])
	return err
}

func readUvarint(r io.Reader) (uint64, error) {
	// Read one byte at a time for varint decoding.
	var x uint64
	var s uint
	for i := 0; ; i++ {
		var b [1]byte
		if _, err := r.Read(b[:]); err != nil {
			return 0, err
		}
		if b[0] < 0x80 {
			return x | uint64(b[0])<<s, nil
		}
		x |= uint64(b[0]&0x7f) << s
		s += 7
		if i >= binary.MaxVarintLen64 {
			return 0, fmt.Errorf("varint overflow")
		}
	}
}
