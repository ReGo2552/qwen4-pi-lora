package displayinvalidation

import (
	"fmt"
	"strings"
)

func describeDisplayInvalidation(doc []message) (string, error) {

	if len(doc) == 0 || doc[0].verb != "PANEL" {
		return "", fmt.Errorf("panel header required")
	}
	w, h := doc[0].number[0], doc[0].number[1]
	back := make([]byte, w*h)
	front := make([]byte, len(back))
	all := false
	var out []string
	for _, m := range doc[1:] {
		switch m.verb {
		case "SET":
			x, y := m.number[0], m.number[1]
			if x >= w || y >= h {
				return "", fmt.Errorf("outside panel")
			}
			back[y*w+x] = byte(m.number[2])
		case "FULL":
			all = true
		case "FLUSH":
			var changes []string
			for y := 0; y < h; y++ {
				for x := 0; x < w; {
					k := y*w + x
					if !all && front[k] == back[k] {
						x++
						continue
					}
					j := x + 1
					for j < w && (all || front[y*w+j] != back[y*w+j] && back[y*w+j] == back[k]) {
						j++
					}
					changes = append(changes, fmt.Sprintf("%d:%d+%d", y, x, j-x))
					x = j
				}
			}
			result := strings.Join(changes, " ")
			if result == "" {
				result = "clean"
			}
			out = append(out, result)
			copy(front, back)
			all = false
		default:
			return "", fmt.Errorf("panel already initialized")
		}
	}
	return strings.Join(out, "\n"), nil

}

// DisplayInvalidation validates a complete document before releasing the resulting report.
func DisplayInvalidation(raw string) (string, error) {
	doc, err := parseDisplayInvalidation(raw)
	if err != nil {
		return "", err
	}
	return describeDisplayInvalidation(doc)
}
