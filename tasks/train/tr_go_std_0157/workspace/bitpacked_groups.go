package bitpackedgroups

import (
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
)

func BitpackedGroups(raw string) (string, error) {

	h, s, ok := strings.Cut(raw, "\n")
	if !ok {
		return "", fmt.Errorf("width required")
	}
	w, e := strconv.Atoi(h)
	if e != nil || w < 1 || w > 16 {
		return "", fmt.Errorf("invalid width")
	}
	b, e := hex.DecodeString(strings.TrimSpace(s))
	if e != nil || len(b)%w != 0 {
		return "", fmt.Errorf("partial group")
	}
	var out []string
	for base := 0; base < len(b)*8; base += w {
		n := 0
		for j := 0; j < w; j++ {
			p := base + j
			if b[p/8]&(1<<uint(7-p%8)) != 0 {
				n |= 1 << uint(j)
			}
		}
		out = append(out, strconv.Itoa(n))
	}
	return strings.Join(out, ","), nil

}
