package main

import (
	"encoding/hex"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/CrypticCO/merkle-batch/batch"
)

func main() {
	flag.Parse()
	args := flag.Args()
	if len(args) != 1 {
		fmt.Fprintln(os.Stderr, "usage: rootsum <path-to-lines.txt>")
		os.Exit(1)
	}

	data, err := os.ReadFile(args[0])
	if err != nil {
		panic(err)
	}
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	payload := [][]byte{}
	for _, l := range lines {
		line := strings.TrimSpace(l)
		if line == "" {
			continue
		}
		payload = append(payload, []byte(line))
	}

	leaves, err := batch.BuildFromLines(payload)
	if err != nil {
		panic(err)
	}
	root, err := batch.Reduce(leaves)
	if err != nil {
		panic(err)
	}

	fmt.Printf("leaves=%d root=%s\n", len(leaves), hex.EncodeToString(root[:]))
}
