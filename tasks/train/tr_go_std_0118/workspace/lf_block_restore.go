package lfblockrestore

import (
	"encoding/hex"
)

func describeLfBlockRestore(doc block) (string, error) {

	var count, start, seen [256]int
	for _, c := range doc.last {
		count[c]++
	}
	for i := 1; i < 256; i++ {
		start[i] = start[i-1] + count[i-1]
	}
	next := make([]int, len(doc.last))
	for i, c := range doc.last {
		next[i] = start[c] + count[c] - 1 - seen[c]
		seen[c]++
	}
	out := make([]byte, len(next))
	row := doc.primary
	for i := len(out) - 1; i >= 0; i-- {
		out[i] = doc.last[row]
		row = next[row]
	}
	return hex.EncodeToString(out), nil

}

// LfBlockRestore validates a complete document before releasing the resulting report.
func LfBlockRestore(raw string) (string, error) {
	doc, err := parseLfBlockRestore(raw)
	if err != nil {
		return "", err
	}
	return describeLfBlockRestore(doc)
}
