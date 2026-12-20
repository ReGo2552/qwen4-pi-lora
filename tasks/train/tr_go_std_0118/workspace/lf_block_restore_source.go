package lfblockrestore

import (
	"bytes"
	"fmt"
	"strconv"
	"strings"
)

type block struct {
	primary int
	last    []byte
}

func parseLfBlockRestore(raw string) (block, error) {

	var b block
	a, r, ok := strings.Cut(strings.TrimSpace(raw), ":")
	if !ok {
		return b, fmt.Errorf("missing index separator")
	}
	n, e := strconv.Atoi(a)
	if e != nil || n < 0 {
		return b, fmt.Errorf("bad primary index")
	}
	b.primary = n
	if r == "" {
		return b, fmt.Errorf("empty payload")
	}
	if r != "" {
		for _, run := range strings.Split(r, ",") {
			f := strings.Fields(run)
			if len(f) != 2 || len(f[1]) != 2 {
				return b, fmt.Errorf("bad run")
			}
			count, e := strconv.Atoi(f[0])
			ch, ec := strconv.ParseUint(f[1], 16, 8)
			if e != nil || ec != nil || count <= 0 || count > 16384-len(b.last) {
				return b, fmt.Errorf("invalid run")
			}
			b.last = append(b.last, bytes.Repeat([]byte{byte(ch)}, count)...)
		}
	}
	if n >= len(b.last) && !(n == 0 && len(b.last) == 0) {
		return b, fmt.Errorf("primary outside block")
	}
	return b, nil

}
