package bdfbearing

import (
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
)

type glyph struct {
	w, h, xoff, yoff int
	rows             [][]byte
}

func parseBdfBearing(raw string) (glyph, error) {

	var g glyph
	lines := strings.Split(strings.TrimSpace(strings.ReplaceAll(raw, "\r\n", "\n")), "\n")
	if len(lines) < 4 || !strings.HasPrefix(lines[0], "STARTCHAR ") || lines[len(lines)-1] != "ENDCHAR" {
		return g, fmt.Errorf("bad glyph envelope")
	}
	bitmap := false
	for _, line := range lines[1 : len(lines)-1] {
		if bitmap {
			row, e := hex.DecodeString(line)
			if e != nil || g.w%8 != 0 || len(row) != g.w/8 {
				return g, fmt.Errorf("bad bitmap row")
			}
			g.rows = append(g.rows, row)
			continue
		}
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}
		switch f[0] {
		case "BITMAP":
			if g.w == 0 {
				return g, fmt.Errorf("no bounding box")
			}
			bitmap = true
		case "BBX":
			if len(f) != 5 || g.w != 0 {
				return g, fmt.Errorf("bad BBX")
			}
			p := []*int{&g.w, &g.h, &g.xoff, &g.yoff}
			for i, x := range p {
				n, e := strconv.Atoi(f[i+1])
				if e != nil {
					return g, e
				}
				*x = n
			}
			if g.w < 1 || g.h < 1 || g.w > 128 || g.h > 128 {
				return g, fmt.Errorf("invalid dimensions")
			}
		}
	}
	if !bitmap || len(g.rows) != g.h {
		return g, fmt.Errorf("bad bitmap height")
	}
	return g, nil

}
