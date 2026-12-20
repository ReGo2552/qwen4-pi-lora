package ptsunwrapper

import (
	"fmt"
	"strconv"
	"strings"
)

func describePtsUnwrapper(doc []message) (string, error) {

	if len(doc) == 0 || doc[0].verb != "START" {
		return "", fmt.Errorf("missing clock size")
	}
	mod := int64(1) << uint(doc[0].number[0])
	half := mod / 2
	var lastRaw, absolute int64
	live := false
	var out []string
	for _, m := range doc[1:] {
		switch m.verb {
		case "RESET":
			live = false
		case "STAMP":
			n := int64(m.number[0])
			if n >= mod {
				return "", fmt.Errorf("stamp outside modulus")
			}
			if !live {
				absolute = n
				live = true
			} else {
				d := n - lastRaw
				if d == half || d == -half {
					return "", fmt.Errorf("ambiguous timestamp")
				}
				if d > half {
					d -= mod
				}
				if d < 0 {
					d += mod
				}
				absolute += d
			}
			lastRaw = n
			out = append(out, strconv.FormatInt(absolute, 10))
		default:
			return "", fmt.Errorf("second START")
		}
	}
	return strings.Join(out, " "), nil

}

// PtsUnwrapper validates a complete document before releasing the resulting report.
func PtsUnwrapper(raw string) (string, error) {
	doc, err := parsePtsUnwrapper(raw)
	if err != nil {
		return "", err
	}
	return describePtsUnwrapper(doc)
}
