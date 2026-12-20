package bdfbearing

import (
	"fmt"
)

func describeBdfBearing(doc glyph) (string, error) {

	xmin, ymin, xmax, ymax := doc.w, doc.h, -1, -1
	for row, scan := range doc.rows {
		for x := 0; x < doc.w; x++ {
			if scan[x/8]&(0x80>>uint(x%8)) == 0 {
				continue
			}
			y := row
			xmin = min(xmin, x)
			xmax = max(xmax, x)
			ymin = min(ymin, y)
			ymax = max(ymax, y)
		}
	}
	if xmax < 0 {
		return "empty", nil
	}
	return fmt.Sprintf("%d,%d..%d,%d", xmin+doc.xoff, ymin+doc.yoff, xmax+doc.xoff, ymax+doc.yoff), nil

}

// BdfBearing validates a complete document before releasing the resulting report.
func BdfBearing(raw string) (string, error) {
	doc, err := parseBdfBearing(raw)
	if err != nil {
		return "", err
	}
	return describeBdfBearing(doc)
}
