package batch_test

import (
	"strings"
	"testing"

	"github.com/CrypticCO/merkle-batch/batch"
)

func TestDeterministicAcrossOrder(t *testing.T) {
	raw := []byte("beta\nalfa\nkappa\n")
	a := dedupLines(strings.Split(string(raw), "\n"))
	raw2 := []byte("kappa\nalfa\nbeta\n") // scrambled input order same lines when split
	b := dedupLines(strings.Split(string(raw2), "\n"))

	leafA, err := batch.BuildFromLines(a)
	if err != nil {
		t.Fatal(err)
	}
	leafB, err := batch.BuildFromLines(b)
	if err != nil {
		t.Fatal(err)
	}
	rA, _ := batch.Reduce(leafA)
	rB, _ := batch.Reduce(leafB)
	if rA != rB {
		t.Fatal("roots differ unexpectedly")
	}
}

func dedupLines(in []string) [][]byte {
	var out [][]byte
	for _, s := range in {
		if s == "" {
			continue
		}
		out = append(out, []byte(strings.TrimSpace(s)))
	}
	return out
}

func TestFailsOnEmpty(t *testing.T) {
	_, err := batch.Reduce([][32]byte{})
	if err == nil {
		t.Fatal("expected error")
	}
}

func BenchmarkReduceSmall(b *testing.B) {
	leaves := make([][32]byte, 128)
	for i := range leaves {
		leaves[i][0] = byte(i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := batch.Reduce(leaves); err != nil {
			b.Fatal(err)
		}
	}
}
