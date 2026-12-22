package numerictypmod

import (
	"fmt"
	"strconv"
	"strings"
)

// NumericTypmod is the entry point used by the local smoke tests.
func NumericTypmod(raw string) (string, error) {

	var rows []string
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		v, e := strconv.ParseInt(line, 10, 32)
		if e != nil {
			return "", e
		}
		if v == -1 {
			rows = append(rows, "numeric")
			continue
		}
		if v < 4 {
			return "", fmt.Errorf("unknown modifier")
		}
		u := uint32(v - 4)
		precision := int(u >> 16)
		bits := int(u & 0x7ff)
		if u&0xf800 != 0 || precision < 1 || precision > 1000 {
			return "", fmt.Errorf("reserved or out-of-range precision")
		}
		scale := bits
		if bits&0x400 != 0 {
			scale -= 0x400
		}
		if scale < -1000 || scale > 1000 {
			return "", fmt.Errorf("scale out of bounds")
		}
		rows = append(rows, fmt.Sprintf("numeric(%d,%d)", precision, scale))
	}
	return strings.Join(rows, "\n"), nil
}
