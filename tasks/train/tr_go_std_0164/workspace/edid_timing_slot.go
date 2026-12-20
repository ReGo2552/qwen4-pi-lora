package edidtimingslot

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"strings"
)

func EdidTimingSlot(raw string) (string, error) {

	b, e := hex.DecodeString(strings.TrimSpace(raw))
	if e != nil || len(b) != 18 || b[17]&128 != 0 {
		return "", fmt.Errorf("invalid progressive DTD")
	}
	clock := int(binary.LittleEndian.Uint16(b)) * 10000
	pair := func(i int) (int, int) { return int(b[i]) + int(b[i+2]>>4)*256, int(b[i+1]) + int(b[i+2]>>4)*256 }
	w, wb := pair(2)
	h, hb := pair(5)
	if w == 0 || h == 0 || clock == 0 {
		return "", fmt.Errorf("not a timing descriptor")
	}
	hz := float64(clock) / float64((w+wb)*(h+hb))
	return fmt.Sprintf("%dx%d@%.2f", w, h, hz), nil

}
