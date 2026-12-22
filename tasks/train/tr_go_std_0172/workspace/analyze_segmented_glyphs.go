package segmentedglyphs

import (
	"fmt"
	"strconv"
	"strings"
)

func materializeSegmentedGlyphs(doc document) (string, error) {

	var out []string
	for _, c := range doc.Queries {
		glyph := 0
		for i, s := range doc.Segments {
			if c < s[0] || c > s[1] {
				continue
			}
			if s[3] == 0 {
				glyph = (c + s[2]) & 65535
			} else {
				k := i + s[3]/2 - len(doc.Segments) + c - s[0]
				if k < 0 || k >= len(doc.Glyphs) {
					return "", fmt.Errorf("glyph word outside table: %d", k)
				}
				val := doc.Glyphs[k]
				if val >= 0 {
					glyph = (val + s[2]) & 65535
				}
			}
			break
		}
		out = append(out, strconv.Itoa(glyph))
	}
	return strings.Join(out, " "), nil
}

// SegmentedGlyphs reports the outcome for a complete input; failed parses never return partial data.
func SegmentedGlyphs(raw string) (string, error) {
	doc, err := decodeSegmentedGlyphs(raw)
	if err != nil {
		return "", err
	}
	return materializeSegmentedGlyphs(doc)
}
