package ldrawhierarchy

import (
	"fmt"
	"strings"
)

func describeLdrawHierarchy(doc []message) (string, error) {

	type xy struct{ x, y int }
	rot := func(p xy, n int) xy {
		for i := 0; i < n; i++ {
			p = xy{-p.y, p.x}
		}
		return p
	}
	models := map[string][]message{}
	name, root := "", ""
	for _, m := range doc {
		if root != "" {
			return "", fmt.Errorf("SHOW must be last")
		}
		switch m.verb {
		case "MODEL":
			_, exists := models[m.text[0]]
			if name != "" || exists {
				return "", fmt.Errorf("duplicate or nested model")
			}
			name = m.text[0]
			models[name] = nil
		case "END":
			if name == "" {
				return "", fmt.Errorf("orphan END")
			}
			name = ""
		case "SHOW":
			if name != "" {
				return "", fmt.Errorf("unfinished model")
			}
			root = m.text[0]
		default:
			if name == "" {
				return "", fmt.Errorf("geometry outside model")
			}
			models[name] = append(models[name], m)
		}
	}
	if root == "" {
		return "", fmt.Errorf("SHOW required")
	}
	active := map[string]bool{}
	used := 0
	var out []string
	var draw func(string, xy, int) error
	draw = func(k string, base xy, r int) error {
		body, ok := models[k]
		if !ok || active[k] || len(active) >= 32 {
			return fmt.Errorf("unavailable or recursive model")
		}
		active[k] = true
		defer delete(active, k)
		for _, m := range body {
			used++
			if used > 4096 {
				return fmt.Errorf("expanded scene too large")
			}
			p := rot(xy{m.number[1], m.number[2]}, 0)
			p.x += base.x
			p.y += base.y
			if m.verb == "DOT" {
				out = append(out, fmt.Sprintf("%s@%d,%d", m.text[0], p.x, p.y))
			} else {
				if e := draw(m.text[0], p, (r+m.number[3])%4); e != nil {
					return e
				}
			}
		}
		return nil
	}
	if e := draw(root, xy{}, 0); e != nil {
		return "", e
	}
	return strings.Join(out, " "), nil

}

// LdrawHierarchy validates a complete document before releasing the resulting report.
func LdrawHierarchy(raw string) (string, error) {
	doc, err := parseLdrawHierarchy(raw)
	if err != nil {
		return "", err
	}
	return describeLdrawHierarchy(doc)
}
