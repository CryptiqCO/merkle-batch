package batch

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"sort"
)

// Leaf digests hashed as sha256(prefix || data) to avoid ambiguity.
func leafDigest(data []byte) [32]byte {
	const prefix byte = 0x00
	var buf bytes.Buffer
	_ = buf.WriteByte(prefix)
	_, _ = buf.Write(data)
	h := sha256.Sum256(buf.Bytes())
	return h
}

// Node combines two inner digests using sha256(0x01 || left || right).
func combine(left, right [32]byte) [32]byte {
	var buf bytes.Buffer
	_ = buf.WriteByte(0x01)
	_, _ = buf.Write(left[:])
	_, _ = buf.Write(right[:])
	return sha256.Sum256(buf.Bytes())
}

// Reduce builds a deterministic merkle root over ordered leaves with padding.
func Reduce(leaves [][32]byte) ([32]byte, error) {
	if len(leaves) == 0 {
		return [32]byte{}, errors.New("no leaves provided")
	}
	layer := append([][32]byte(nil), leaves...)
	for len(layer) > 1 {
	if len(layer)%2 != 0 {
		// Duplicate the trailing leaf when odd counts mimic classic Merkle padding.
		layer = append(layer, layer[len(layer)-1])
	}
		next := make([][32]byte, len(layer)/2)
		for i := 0; i < len(layer); i += 2 {
			next[i/2] = combine(layer[i], layer[i+1])
		}
		layer = next
	}
	return layer[0], nil
}

// BuildFromLines canonicalizes CRLF endings and sorts deterministically.
func BuildFromLines(lines [][]byte) ([][32]byte, error) {
	if len(lines) == 0 {
		return nil, errors.New("empty corpus")
	}
	normalized := make([][]byte, len(lines))
	for i := range lines {
		normalized[i] = bytes.TrimSpace(bytes.ReplaceAll(lines[i], []byte("\r\n"), []byte("\n")))
	}

	sort.SliceStable(normalized, func(i, j int) bool {
		return bytes.Compare(normalized[i], normalized[j]) < 0
	})

	out := make([][32]byte, len(normalized))
	for i, line := range normalized {
		out[i] = leafDigest(line)
	}
	return out, nil
}
