package colorlayers

import (
	"fmt"
	"strings"
)

func materializeColorLayers(doc document) (string, error) {

	var out []string
	for _, l := range doc.Layers {
		rgba := strings.ToLower(doc.Foreground)
		if l[1] != 65535 {
			c := strings.ToLower(doc.Palette[l[1]])
			rgba = c[6:8] + c[4:6] + c[2:4] + c[0:2]
		}
		if rgba[6:] == "00" {
			continue
		}
		out = append(out, fmt.Sprintf("%d:#%s", l[0], rgba))
	}
	return strings.Join(out, " "), nil
}

// ColorLayers reports the outcome for a complete input; failed parses never return partial data.
func ColorLayers(raw string) (string, error) {
	doc, err := decodeColorLayers(raw)
	if err != nil {
		return "", err
	}
	return materializeColorLayers(doc)
}
