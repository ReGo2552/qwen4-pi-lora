package damagedlabels

import (
	"encoding/hex"
	"fmt"
	"strings"
	"unicode/utf8"
)

// DamagedLabels is the entry point used by the local smoke tests.
func DamagedLabels(raw string) (string, error) {

	b, e := hex.DecodeString(strings.TrimSpace(raw))
	if e != nil {
		return "", e
	}
	var out strings.Builder
	bad, total := false, 0
	for len(b) > 0 {
		r, n := utf8.DecodeRune(b)
		if r == utf8.RuneError {
			total++
			if !bad {
				out.WriteString("[bad]")
			}
			bad = true
		} else {
			out.Write(b[:n])
			bad = false
		}
		b = b[n:]
	}
	return fmt.Sprintf("%s|%d", out.String(), total), nil
}
