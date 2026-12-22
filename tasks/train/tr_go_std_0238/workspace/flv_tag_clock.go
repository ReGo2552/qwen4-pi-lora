package flvtagclock

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"strings"
)

// FlvTagClock is the entry point used by the local smoke tests.
func FlvTagClock(raw string) (string, error) {

	b, e := hex.DecodeString(strings.TrimSpace(raw))
	if e != nil {
		return "", e
	}
	var out []string
	for len(b) > 0 {
		if len(b) < 15 {
			return "", fmt.Errorf("short tag")
		}
		typ := int(b[0])
		if typ != 8 && typ != 9 && typ != 18 || b[8] != 0 || b[9] != 0 || b[10] != 0 {
			return "", fmt.Errorf("invalid tag header")
		}
		u24 := func(p []byte) uint32 { return uint32(p[0])<<16 | uint32(p[1])<<8 | uint32(p[2]) }
		n := int(u24(b[1:]))
		if n > len(b)-15 || binary.BigEndian.Uint32(b[11+n:]) != uint32(11+n) {
			return "", fmt.Errorf("bad previous-tag size")
		}
		ts := uint32(b[7])<<16 | u24(b[4:])
		out = append(out, fmt.Sprintf("%d@%d+%d", typ, ts, n))
		b = b[15+n:]
	}
	return strings.Join(out, ","), nil
}
