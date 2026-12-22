package posixzonecard

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// PosixZoneCard is the entry point used by the local smoke tests.
func PosixZoneCard(raw string) (string, error) {

	pat := regexp.MustCompile("^(<[A-Za-z0-9+_-]+>|[A-Za-z]{3,})([+-]?[0-9]{1,2}(?::[0-9]{2}){0,2})(?:(<[A-Za-z0-9+_-]+>|[A-Za-z]{3,})([+-]?[0-9]{1,2}(?::[0-9]{2}){0,2})?)?$")
	m := pat.FindStringSubmatch(raw)
	if m == nil {
		return "", fmt.Errorf("unsupported TZ card")
	}
	offset := func(s string) (int, error) {
		neg := 1
		if len(s) > 0 && s[0] == '-' {
			neg = -1
			s = s[1:]
		} else {
			s = strings.TrimPrefix(s, "+")
		}
		p := strings.Split(s, ":")
		v := [3]int{}
		for j, x := range p {
			v[j], _ = strconv.Atoi(x)
		}
		if v[0] > 24 || v[1] >= 60 || v[2] >= 60 {
			return 0, fmt.Errorf("invalid offset")
		}
		return -neg * (v[0]*3600 + v[1]*60 + v[2]), nil
	}
	std, e := offset(m[2])
	if e != nil {
		return "", e
	}
	out := fmt.Sprintf("%s=%d", strings.Trim(m[1], "<>"), std)
	if m[3] != "" {
		dst := std - 3600
		if m[4] != "" {
			dst, e = offset(m[4])
			if e != nil {
				return "", e
			}
		}
		out += fmt.Sprintf(";%s=%d", strings.Trim(m[3], "<>"), dst)
	}
	return out, nil
}
