package bracketexpander

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var recipe = regexp.MustCompile("^([^{}]*)\\{([0-9]{1,3})\\.\\.([0-9]{1,3})\\}([^{}]*)$")

func ExpandLabels(s string) ([]string, error) {
	if !strings.ContainsAny(s, "{}") {
		return []string{s}, nil
	}
	m := recipe.FindStringSubmatch(s)
	if m == nil {
		return nil, fmt.Errorf("bad label range")
	}
	a, _ := strconv.Atoi(m[2])
	b, _ := strconv.Atoi(m[3])
	width := 0
	for _, part := range m[2:4] {
		if len(part) > 1 && part[0] == '0' {
			width = len(m[2])
			break
		}
	}
	step := 1
	if b < a {
		step = -1
	}
	var out []string
	for i := a; ; i += step {
		out = append(out, m[1]+fmt.Sprintf("%0*d", width, i)+m[4])
		if i == b {
			break
		}
	}
	return out, nil
}
