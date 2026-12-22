package icondirectory

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
)

// IconDirectory is the entry point used by the local smoke tests.
func IconDirectory(raw string) (string, error) {

	a, b, ok := strings.Cut(raw, "\n")
	k, e := strconv.Atoi(a)
	p, f := hex.DecodeString(strings.TrimSpace(b))
	if !ok || e != nil || f != nil || k < 1 || k > 256 || len(p) < 6 || binary.LittleEndian.Uint32(p) != 65536 {
		return "", fmt.Errorf("invalid icon header")
	}
	n := int(binary.LittleEndian.Uint16(p[4:]))
	if n < 1 || len(p) != 6+16*n {
		return "", fmt.Errorf("bad directory length")
	}
	best, edge, bits := -1, 0, 0
	dim := func(v byte) int {
		if v == 0 {
			return 0
		}
		return int(v)
	}
	for j := 0; j < n; j++ {
		ent := p[6+16*j:]
		w, h := dim(ent[0]), dim(ent[1])
		depth := int(binary.LittleEndian.Uint16(ent[6:]))
		if w != h {
			continue
		}
		better := best < 0 || w == edge && depth > bits || w >= k && (edge < k || w < edge) || w < k && edge < k && w > edge
		if better {
			best, edge, bits = j, w, depth
		}
	}
	if best < 0 {
		return "", fmt.Errorf("no square icon")
	}
	return fmt.Sprintf("%d:%d:%d", best, edge, bits), nil
}
