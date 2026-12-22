package screenorigin

import (
	"fmt"
	"strings"
)

func materializeScreenOrigin(doc document) (string, error) {

	rows := make([]string, doc.Height)
	for y := 0; y < doc.Height; y++ {
		sy := y
		if doc.Descriptor&32 == 0 {
			sy = doc.Height - 1 - y
		}
		var row []string
		for x := 0; x < doc.Width; x++ {
			sx := x
			if doc.Descriptor&16 != 0 {
				sx = doc.Width - 1 - x
			}
			p := 3 * (sy*doc.Width + sx)
			row = append(row, fmt.Sprintf("%02x%02x%02x", doc.pixels[p], doc.pixels[p+1], doc.pixels[p+2]))
		}
		rows[y] = strings.Join(row, " ")
	}
	return strings.Join(rows, "/"), nil
}

// ScreenOrigin reports the outcome for a complete input; failed parses never return partial data.
func ScreenOrigin(raw string) (string, error) {
	doc, err := decodeScreenOrigin(raw)
	if err != nil {
		return "", err
	}
	return materializeScreenOrigin(doc)
}
