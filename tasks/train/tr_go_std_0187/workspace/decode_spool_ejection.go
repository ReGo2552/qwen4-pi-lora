package spoolejection

import (
	"fmt"
	"strings"
)

type directive struct{ kind, arg string }
type document []directive

func decodeSpoolEjection(raw string) (document, error) {

	var ds document
	for j, line := range strings.Split(raw, "\n") {
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}
		d := directive{kind: f[0]}
		switch d.kind {
		case "MODE":
			if len(f) != 2 {
				return nil, fmt.Errorf("mode missing")
			}
			d.arg = strings.TrimSpace(f[1])
			if d.arg != "simplex" && d.arg != "duplex" {
				return nil, fmt.Errorf("unknown mode")
			}
		case "PAGE":
			if len(f) != 2 || f[1] == "-" || strings.Contains(f[1], "/") {
				return nil, fmt.Errorf("invalid page")
			}
			d.arg = f[1]
		case "FLUSH":
			if len(f) != 1 {
				return nil, fmt.Errorf("flush with extra arguments")
			}
		default:
			return nil, fmt.Errorf("bad line %d", j+1)
		}
		ds = append(ds, d)
	}
	return ds, nil
}
