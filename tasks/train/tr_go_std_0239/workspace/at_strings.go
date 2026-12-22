package atstrings

import (
	"encoding/json"
	"fmt"
	"strings"
)

// AtStrings is the entry point used by the local smoke tests.
func AtStrings(raw string) (string, error) {

	out := []string{}
	for i := 0; i < len(raw); {
		if raw[i] != '@' {
			i++
			continue
		}
		i++
		var b strings.Builder
		closed := false
		for i < len(raw) {
			if raw[i] != '@' {
				b.WriteByte(raw[i])
				i++
				continue
			}
			if i+1 < len(raw) && raw[i+1] == '@' {
				b.WriteByte('@')
				i++
				continue
			}
			closed = true
			i++
			break
		}
		if !closed {
			return "", fmt.Errorf("unclosed at-string")
		}
		out = append(out, b.String())
	}
	p, e := json.Marshal(out)
	return string(p), e
}
