package fatextentwalk

import (
	"encoding/hex"
	"fmt"
)

func describeFat12ExtentWalk(doc volume) (string, error) {

	if doc.length == 0 {
		if doc.first != 0 {
			return "", fmt.Errorf("bad empty file")
		}
		return "", nil
	}
	n := doc.first
	seen := map[int]bool{}
	var data []byte
	for len(data) < doc.length {
		if n < 2 || n >= len(doc.next) || seen[n] || n >= 0xff0 {
			return "", fmt.Errorf("invalid cluster chain")
		}
		seen[n] = true
		data = append(data, doc.blocks[n-2]...)
		n = doc.next[n]
	}
	if n < 0xff0 || n > 0xfff {
		return "", fmt.Errorf("missing end marker")
	}
	return hex.EncodeToString(data[:doc.length]), nil

}

// Fat12ExtentWalk validates a complete document before releasing the resulting report.
func Fat12ExtentWalk(raw string) (string, error) {
	doc, err := parseFat12ExtentWalk(raw)
	if err != nil {
		return "", err
	}
	return describeFat12ExtentWalk(doc)
}
