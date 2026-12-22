package listordinals

import (
	"strconv"
	"strings"
)

func materializeListOrdinals(doc document) (string, error) {

	var rows []string
	var walk func(*list, string)
	walk = func(l *list, prefix string) {
		step, n := 1, 1
		if l.Reversed {
			step = -1
			n = len(l.Items)
		}
		if l.Start != nil {
			n = *l.Start
		}
		for _, it := range l.Items {
			if it.Value != nil {
				n = *it.Value
			}
			label := prefix + strconv.Itoa(n)
			rows = append(rows, label)
			if it.Child != nil {
				walk(it.Child, label+".")
			}
			if it.Value != nil {
				n++
			} else {
				n += step
			}
		}
	}
	walk((*list)(&doc), "")
	return strings.Join(rows, " "), nil
}

// ListOrdinals reports the outcome for a complete input; failed parses never return partial data.
func ListOrdinals(raw string) (string, error) {
	doc, err := decodeListOrdinals(raw)
	if err != nil {
		return "", err
	}
	return materializeListOrdinals(doc)
}
