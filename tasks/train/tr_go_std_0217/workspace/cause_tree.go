package causetree

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

func CancelLabel(c context.Context) string {
	if e := c.Err(); e != nil {
		return e.Error()
	}
	return "-"
}

// CauseTree is the entry point used by the local smoke tests.
func CauseTree(raw string) (string, error) {

	p, stop := context.WithCancelCause(context.Background())
	defer stop(nil)
	c, leave := context.WithCancelCause(p)
	defer leave(nil)
	var out []string
	for _, line := range strings.Split(raw, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		w := strings.Fields(line)
		if len(w) != 2 {
			return "", fmt.Errorf("operation and label required")
		}
		var e error
		if w[1] != "NONE" {
			e = errors.New(w[1])
		}
		switch w[0] {
		case "P":
			stop(e)
		case "C":
			leave(e)
		default:
			return "", fmt.Errorf("unknown context")
		}
		out = append(out, CancelLabel(p)+"/"+CancelLabel(c))
	}
	return strings.Join(out, "\n"), nil
}
