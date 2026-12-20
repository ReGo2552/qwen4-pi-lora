package xcolorscaling

import (
	"fmt"
	"strconv"
	"strings"
)

func X11ColorScaling(raw string) (string, error) {

	var out []string
	for _, line := range strings.Split(raw, "\n") {
		s := strings.TrimSpace(line)
		if s == "" {
			continue
		}
		v, ok := strings.CutPrefix(s, "rgb:")
		if !ok {
			return "", fmt.Errorf("rgb: prefix required")
		}
		parts := strings.Split(v, "/")
		if len(parts) != 3 {
			return "", fmt.Errorf("three channels required")
		}
		var rgbLine strings.Builder
		rgbLine.WriteByte('#')
		for _, p := range parts {
			if len(p) < 1 || len(p) > 4 {
				return "", fmt.Errorf("channel width")
			}
			x, e := strconv.ParseUint(p, 16, 16)
			if e != nil {
				return "", e
			}
			den := uint64(1)<<(4*len(p)) - 1
			scaled := x * 65535 / (den + 1)
			fmt.Fprintf(&rgbLine, "%04x", scaled)
		}
		out = append(out, rgbLine.String())
	}
	return strings.Join(out, "\n"), nil

}
