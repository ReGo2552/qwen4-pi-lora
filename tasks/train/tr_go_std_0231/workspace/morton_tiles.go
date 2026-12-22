package mortontiles

import (
	"fmt"
	"strconv"
	"strings"
)

// MortonTiles is the entry point used by the local smoke tests.
func MortonTiles(raw string) (string, error) {

	var out []string
	for _, line := range strings.Split(raw, "\n") {
		w := strings.Fields(line)
		if len(w) == 0 {
			continue
		}
		if len(w) < 3 {
			return "", fmt.Errorf("missing operands")
		}
		d, e := strconv.Atoi(w[1])
		if e != nil || d < 1 || d > 16 {
			return "", fmt.Errorf("depth")
		}
		read := func(s string, b int) (uint64, error) { return strconv.ParseUint(s, 10, b) }
		switch w[0] {
		case "E":
			if len(w) != 4 {
				return "", fmt.Errorf("two coordinates required")
			}
			x, e := read(w[2], d)
			if e != nil {
				return "", e
			}
			y, e := read(w[3], d)
			if e != nil {
				return "", e
			}
			var c uint64
			for i := 0; i < d; i++ {
				c |= ((x >> i) & 1) << (2 * i)
				c |= ((y >> i) & 1) << (2 * i)
			}
			out = append(out, strconv.FormatUint(c, 10))
		case "D":
			if len(w) != 3 {
				return "", fmt.Errorf("one address required")
			}
			c, e := read(w[2], 2*d)
			if e != nil {
				return "", e
			}
			var x, y uint64
			for i := 0; i < d; i++ {
				x |= ((c >> (2 * i)) & 1) << i
				y |= ((c >> (2*i + 1)) & 1) << i
			}
			out = append(out, fmt.Sprintf("%d,%d", x, y))
		default:
			return "", fmt.Errorf("mode")
		}
	}
	return strings.Join(out, "\n"), nil
}
