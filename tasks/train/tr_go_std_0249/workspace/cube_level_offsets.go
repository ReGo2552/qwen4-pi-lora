package cubeleveloffsets

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
)

// CubeLevelOffsets is the entry point used by the local smoke tests.
func CubeLevelOffsets(raw string) (string, error) {

	h, s, ok := strings.Cut(raw, "\n")
	w := strings.Fields(h)
	if !ok || len(w) != 2 {
		return "", fmt.Errorf("two header fields required")
	}
	f, e := strconv.Atoi(w[0])
	l, g := strconv.Atoi(w[1])
	b, d := hex.DecodeString(strings.TrimSpace(s))
	if e != nil || g != nil || d != nil || (f != 1 && f != 6) || l < 1 || l > 16 {
		return "", fmt.Errorf("bad mip header")
	}
	pos := 0
	var out []string
	for i := 0; i < l; i++ {
		if len(b)-pos < 4 {
			return "", fmt.Errorf("missing imageSize")
		}
		n := uint64(binary.LittleEndian.Uint32(b[pos:]))
		pos += 4
		if n == 0 {
			return "", fmt.Errorf("zero imageSize")
		}
		stride := n
		var faces []string
		for j := 0; j < f; j++ {
			if stride > uint64(len(b)-pos) {
				return "", fmt.Errorf("truncated face")
			}
			faces = append(faces, strconv.Itoa(pos))
			pos += int(stride)
		}
		out = append(out, strings.Join(faces, ","))
	}
	if pos != len(b) {
		return "", fmt.Errorf("trailing bytes")
	}
	return strings.Join(out, "/"), nil
}
