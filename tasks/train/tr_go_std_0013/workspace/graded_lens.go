package main

import (
	"fmt"
	"strconv"
	"strings"
)

func LensTicks(input string) (string, error) {

	s := strings.TrimSpace(input)
	sgn := 1
	if strings.HasPrefix(s, "-") {
		sgn = -1
		s = s[1:]
	} else if strings.HasPrefix(s, "+") {
		s = s[1:]
	}
	a, b, dot := strings.Cut(s, ".")
	if a == "" || dot && (len(b) < 1 || len(b) > 2) {
		return "", fmt.Errorf("bad decimal")
	}
	for _, r := range a + b {
		if r < '0' || r > '9' {
			return "", fmt.Errorf("bad digit")
		}
	}
	v, e := strconv.Atoi(a)
	if e != nil || v > 100 {
		return "", fmt.Errorf("out of range")
	}
	q := 0
	if len(b) > 0 {
		q = int(b[0]-'0') * 10
	}
	if len(b) == 2 {
		q += int(b[1] - '0')
	}
	if q%25 != 0 && v*100+q > 10000 {
		return "", fmt.Errorf("not an allowed tick")
	}
	return strconv.Itoa(sgn * (v*100 + q) / 25), nil
}
