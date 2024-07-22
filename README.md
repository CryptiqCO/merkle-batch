# merkle-batch

Educational **Merkle tree** utilities in Go: batch hashing, deterministic leaf ordering proofs, and a tiny CLI for inspecting roots over UTF-8 lines.

Inspired by accumulator patterns used in tamper-evident logs, blockchain headers, and software supply-chain transparency.

## Commands

```bash
go run ./cmd/rootsum -- testdata/demo.txt
```

## Library

See hashing helpers in `batch/tree.go`; tests cover malformed inputs and deterministic ordering (`sort.SliceStable`).

## Status

Toy-grade code for learning—not an audited cryptographic primitive.
