package copiedformularefs

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

type formula struct {
	dx, dy int
	body   string
}

func nameByte(b byte) bool {
	return b >= 'A' && b <= 'Z' || b >= 'a' && b <= 'z' || b >= '0' && b <= '9' || b == '_' || b == '.'
}

var address = regexp.MustCompile("^([$]?)([A-Z]{1,3})([$]?)([1-9][0-9]*)")

func letters(n int) string {
	s := ""
	for n > 0 {
		n--
		s = string(byte('A'+n%26)) + s
		n /= 26
	}
	return s
}

func parseCopiedFormulaRefs(raw string) (formula, error) {

	var f formula
	header, body, ok := strings.Cut(raw, "\n")
	if !ok {
		return f, fmt.Errorf("offset header missing")
	}
	p := strings.Fields(header)
	if len(p) != 2 {
		return f, fmt.Errorf("offset arity")
	}
	dst := []*int{&f.dy, &f.dx}
	for i, s := range p {
		v, e := strconv.Atoi(s)
		if e != nil || v < -1048576 || v > 1048576 {
			return f, fmt.Errorf("offset out of bounds")
		}
		*dst[i] = v
	}
	f.body = body
	return f, nil

}
