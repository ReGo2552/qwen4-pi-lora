package desktopfields

import (
	"encoding/json"
	"fmt"
	"strings"
)

// DesktopFields is the entry point used by the local smoke tests.
func DesktopFields(raw string) (string, error) {

	var d struct {
		Args, Files []string
		Name, Icon  string
	}
	if e := json.Unmarshal([]byte(raw), &d); e != nil {
		return "", e
	}
	for _, f := range d.Files {
		if f == "" {
			return "", fmt.Errorf("empty file name")
		}
	}
	out := []string{}
	for _, a := range d.Args {
		switch a {
		case "%F":
			out = append(out, strings.Join(d.Files, " "))
		case "%f":
			if len(d.Files) > 0 {
				out = append(out, d.Files[0])
			}
		case "%i":
			if d.Icon != "" {
				out = append(out, "--icon", d.Icon)
			}
		default:
			var b strings.Builder
			for j := 0; j < len(a); j++ {
				if a[j] != '%' {
					b.WriteByte(a[j])
					continue
				}
				j++
				if j == len(a) {
					return "", fmt.Errorf("dangling field code")
				}
				switch a[j] {
				case '%':
					b.WriteByte('%')
				case 'c':
					b.WriteString(d.Name)
				default:
					return "", fmt.Errorf("invalid field escape")
				}
			}
			out = append(out, b.String())
		}
	}
	p, e := json.Marshal(out)
	return string(p), e
}
