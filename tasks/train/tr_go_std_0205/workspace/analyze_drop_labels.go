package droplabels

import (
	"fmt"
	"strconv"
	"strings"
)

func materializeDropLabels(doc document) (string, error) {

	var out []string
	for _, c := range doc {
		if c.kind == "D" {
			out = append(out, strconv.Itoa(c.frames))
			continue
		}
		blocks := c.frames / 17982
		r := c.frames % 17982
		nom := c.frames + 18*blocks
		if r > 1800 {
			nom += 2 * (1 + (r-1800)/1798)
		}
		h := nom / (3600 * 30)
		m := nom / (60 * 30) % 60
		s := nom / 30 % 60
		f := nom % 30
		out = append(out, fmt.Sprintf("%02d:%02d:%02d;%02d", h, m, s, f))
	}
	return strings.Join(out, "\n"), nil
}

// DropLabels reports the outcome for a complete input; failed parses never return partial data.
func DropLabels(raw string) (string, error) {
	doc, err := decodeDropLabels(raw)
	if err != nil {
		return "", err
	}
	return materializeDropLabels(doc)
}
