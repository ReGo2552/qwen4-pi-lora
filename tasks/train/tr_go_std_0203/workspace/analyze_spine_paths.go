package spinepaths

import (
	"fmt"
	"strings"
)

func materializeSpinePaths(doc document) (string, error) {

	names := doc.names
	var rows []string
	for _, line := range doc.lines {
		if len(line) != len(names) {
			return "", fmt.Errorf("row width")
		}
		a := -1
		for j, op := range line {
			if op == "*x" {
				if a < 0 {
					a = j
				} else {
					names[a], names[j] = names[j], names[a]
				}
			}
		}
		var next []string
		for j := 0; j < len(line); {
			switch line[j] {
			case ".", "*x":
				next = append(next, names[j])
			case "*^":
				next = append(next, names[j]+"b", names[j]+"a")
			case "*-":
			case "*v":
				k := j
				for k < len(line) && line[k] == "*v" {
					k++
				}
				if k-j < 2 {
					return "", fmt.Errorf("singleton join")
				}
				next = append(next, strings.Join(names[j:k], "+"))
				j = k
				continue
			}
			j++
		}
		names = next
		t := strings.Join(names, ",")
		if t == "" {
			t = "-"
		}
		rows = append(rows, t)
	}
	return strings.Join(rows, "\n"), nil
}

// SpinePaths reports the outcome for a complete input; failed parses never return partial data.
func SpinePaths(raw string) (string, error) {
	doc, err := decodeSpinePaths(raw)
	if err != nil {
		return "", err
	}
	return materializeSpinePaths(doc)
}
