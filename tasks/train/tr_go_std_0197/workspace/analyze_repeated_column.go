package repeatedcolumn

import (
	"encoding/json"
	"fmt"
)

func materializeRepeatedColumn(doc document) (string, error) {

	rows := make([][]*int, 0)
	open := false
	for _, x := range doc.cells {
		if x.rep == 0 {
			open = x.def >= 2
			if x.def == 0 {
				rows = append(rows, nil)
				continue
			}
			rows = append(rows, []*int{})
			if x.def == 1 {
				continue
			}
		} else if !open || x.def < 3 {
			return "", fmt.Errorf("invalid continuation")
		}
		j := len(rows) - 1
		if x.def == 2 {
			rows[j] = append(rows[j], nil)
		} else {
			v := x.val
			rows[j] = append(rows[j], &v)
		}
	}
	b, e := json.Marshal(rows)
	return string(b), e
}

// RepeatedColumn reports the outcome for a complete input; failed parses never return partial data.
func RepeatedColumn(raw string) (string, error) {
	doc, err := decodeRepeatedColumn(raw)
	if err != nil {
		return "", err
	}
	return materializeRepeatedColumn(doc)
}
