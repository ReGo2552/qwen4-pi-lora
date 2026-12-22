package tagextent

import (
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
)

// TagExtent is the entry point used by the local smoke tests.
func TagExtent(raw string) (string, error) {

	b, e := hex.DecodeString(strings.TrimSpace(raw))
	if e != nil || len(b) != 10 || string(b[:3]) != "ID3" || b[3] < 3 || b[3] > 4 || b[4] == 255 {
		return "", fmt.Errorf("unsupported header")
	}
	allowed := byte(0xe0)
	if b[3] == 4 {
		allowed = 0xf0
	}
	if b[5]&^allowed != 0 {
		return "", fmt.Errorf("reserved flags")
	}
	n := 0
	for _, v := range b[6:] {
		if v&0x80 != 0 {
			return "", fmt.Errorf("not synchsafe")
		}
		n = (n << 8) | int(v)
	}
	n += 10
	if b[5]&0x10 != 0 {
		n += 10
	}
	return strconv.Itoa(n), nil
}
