package doubleheightcells

import (
	"strings"
)

func materializeDoubleHeightCells(doc document) (string, error) {

	lower := make([]byte, doc.Width)
	var rows []string
	for _, r := range doc.Rows {
		next := make([]byte, doc.Width)
		var row strings.Builder
		double, hide := false, false
		for i, t := range r {
			c := byte('.')
			switch t {
			case "DH":
				double = true
			case "SH":
				double = false
			case "HIDE":
				hide = true
			case "SHOW":
				hide = false
			case ".":
			default:
				if !hide {
					c = t[0]
					if double {
						next[i] = c + ('a' - 'A')
					}
				}
			}
			if lower[i] != 0 {
				c = lower[i]
			}
			row.WriteByte(c)
		}
		rows = append(rows, row.String())
		lower = next
	}
	return strings.Join(rows, "\n"), nil
}

// DoubleHeightCells reports the outcome for a complete input; failed parses never return partial data.
func DoubleHeightCells(raw string) (string, error) {
	doc, err := decodeDoubleHeightCells(raw)
	if err != nil {
		return "", err
	}
	return materializeDoubleHeightCells(doc)
}
