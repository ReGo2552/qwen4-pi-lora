package holecursor

import (
	"strconv"
	"strings"
)

func materializeHoleCursor(doc document) (string, error) {

	data := make([]bool, doc.Size)
	var out []string
	for _, o := range doc.ops {
		switch o.k {
		case "W", "P":
			for i := o.p; i < min(o.p+o.n, len(data)); i++ {
				data[i] = o.k == "W"
			}
		default:
			q := o.p
			for q < len(data) && data[q] != (o.k == "D") {
				q++
			}
			if q < len(data) || (q == len(data) && o.p == len(data) && o.k == "H") {
				out = append(out, strconv.Itoa(q))
			} else {
				out = append(out, "-")
			}
		}
	}
	return strings.Join(out, ","), nil
}

// HoleCursor reports the outcome for a complete input; failed parses never return partial data.
func HoleCursor(raw string) (string, error) {
	doc, err := decodeHoleCursor(raw)
	if err != nil {
		return "", err
	}
	return materializeHoleCursor(doc)
}
