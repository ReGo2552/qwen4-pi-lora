package printerattributes

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"strings"
)

// PrinterAttributes is the entry point used by the local smoke tests.
func PrinterAttributes(raw string) (string, error) {

	key, s, ok := strings.Cut(raw, "\n")
	if !ok || key == "" {
		return "", fmt.Errorf("key required")
	}
	b, e := hex.DecodeString(strings.TrimSpace(s))
	if e != nil {
		return "", e
	}
	result := "missing"
	found := false
	for len(b) > 0 {
		n := int(b[0])
		b = b[1:]
		if n > len(b) {
			return "", fmt.Errorf("truncated TXT element")
		}
		seg := b[:n]
		b = b[n:]
		if n == 0 {
			continue
		}
		k, v, has := bytes.Cut(seg, []byte("="))
		if len(k) == 0 {
			return "", fmt.Errorf("empty record key")
		}
		for _, x := range k {
			if x < 32 || x > 126 {
				return "", fmt.Errorf("invalid ASCII key")
			}
		}
		if (!found || result != "missing") && strings.EqualFold(string(k), key) {
			found = true
			if has {
				result = "value:" + hex.EncodeToString(v)
			} else {
				result = "flag"
			}
		}
	}
	return result, nil
}
