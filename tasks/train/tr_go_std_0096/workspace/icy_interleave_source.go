package icyinterleave

import (
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
)

type slot struct {
	offset int
	fields string
}

func parseIcyInterleave(raw string) ([]slot, error) {

	a, b, ok := strings.Cut(raw, "\n")
	if !ok {
		return nil, fmt.Errorf("metaint and body required")
	}
	n, e := strconv.Atoi(strings.TrimSpace(a))
	if e != nil || n < 1 || n > 8192 {
		return nil, fmt.Errorf("metaint")
	}
	data, e := hex.DecodeString(strings.TrimSpace(b))
	if e != nil {
		return nil, e
	}
	var out []slot
	aud := 0
	for len(data) >= n {
		data = data[n:]
		aud += n
		if len(data) == 0 {
			return nil, fmt.Errorf("missing metadata length")
		}
		size := int(data[0])
		data = data[1:]
		if len(data) < size {
			return nil, fmt.Errorf("truncated metadata")
		}
		txt := strings.TrimRight(string(data[:size]), "\x00")
		out = append(out, slot{aud, txt})
		data = data[size:]
	}
	return out, nil

}
