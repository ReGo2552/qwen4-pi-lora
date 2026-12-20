package qoipalettehistory

import (
	"encoding/hex"
	"fmt"
	"strings"
)

func QoiPaletteHistory(raw string) (string, error) {

	b, e := hex.DecodeString(strings.TrimSpace(raw))
	if e != nil {
		return "", e
	}
	var slots [64][4]byte
	p := [4]byte{0, 0, 0, 255}
	var out []string
	for len(b) > 0 {
		op := b[0]
		b = b[1:]
		switch {
		case op == 254 || op == 255:
			n := 3
			if op == 255 {
				n = 4
			}
			if len(b) < n {
				return "", fmt.Errorf("truncated literal")
			}
			copy(p[:n], b[:n])
			if op == 254 {
				p[3] = 255
			}
			b = b[n:]
		case op < 64:
			p = slots[op]
		default:
			return "", fmt.Errorf("unsupported opcode")
		}
		k := (int(p[0])*3 + int(p[1])*5 + int(p[2])*7 + int(p[3])*11) % 64
		slots[k] = p
		out = append(out, hex.EncodeToString(p[:]))
	}
	return strings.Join(out, " "), nil

}
