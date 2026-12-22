package coveredcells

import (
	"encoding/json"
	"fmt"
)

func materializeCoveredCells(doc document) (string, error) {

	sheet := make([][]string, 0)
	for _, r := range doc.Rows {
		cells := make([]string, 0)
		pending := 0
		for _, c := range r.Cells {
			for k := 0; k < c.Repeat; k++ {
				if len(cells) == 256 {
					return "", fmt.Errorf("row too wide")
				}
				if c.Covered {
					if pending == 0 {
						return "", fmt.Errorf("orphan covered cell")
					}
					pending--
					cells = append(cells, "", "")
					continue
				}
				if pending != 0 {
					return "", fmt.Errorf("missing covered cell")
				}
				cells = append(cells, c.Value)
				pending = max(0, c.Span-1)
			}
		}
		if pending != 0 || len(sheet)+r.Repeat > 256 {
			return "", fmt.Errorf("incomplete or oversized sheet")
		}
		for j := 0; j < r.Repeat; j++ {
			sheet = append(sheet, cells)
		}
	}
	b, e := json.Marshal(sheet)
	return string(b), e
}

// CoveredCells reports the outcome for a complete input; failed parses never return partial data.
func CoveredCells(raw string) (string, error) {
	doc, err := decodeCoveredCells(raw)
	if err != nil {
		return "", err
	}
	return materializeCoveredCells(doc)
}
