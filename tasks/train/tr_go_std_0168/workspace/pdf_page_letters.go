package pdfpageletters

import (
	"fmt"
	"strconv"
	"strings"
)

func PdfPageLetters(raw string) (string, error) {

	rows := strings.Split(strings.TrimSpace(raw), "\n")
	n, e := strconv.Atoi(rows[0])
	if e != nil || n < 0 || n > 200 {
		return "", fmt.Errorf("page count")
	}
	type run struct {
		index, start int
		s, prefix    string
	}
	var rules []run
	for _, row := range rows[1:] {
		f := strings.SplitN(row, "|", 4)
		if len(f) != 4 {
			return "", fmt.Errorf("rule shape")
		}
		a, e := strconv.Atoi(f[0])
		v, err := strconv.Atoi(f[2])
		if e != nil || err != nil || a < 0 || a >= n || v < 1 || v > 5000 || len(rules) == 0 && a != 0 || len(rules) > 0 && a <= rules[len(rules)-1].index {
			return "", fmt.Errorf("index or start")
		}
		switch f[1] {
		case "D", "A", "a", "none":
		default:
			return "", fmt.Errorf("label style")
		}
		rules = append(rules, run{a, v, f[1], f[3]})
	}
	if len(rules) == 0 {
		rules = append(rules, run{0, 1, "D", ""})
	}
	var out []string
	j := 0
	for i := 0; i < n; i++ {
		if j+1 < len(rules) && rules[j+1].index == i {
			j++
		}
		r := rules[j]
		v := r.start + i - r.index
		s := ""
		switch r.s {
		case "D":
			s = strconv.Itoa(v)
		case "A", "a":
			first := 'A'
			if r.s == "a" {
				first = 'a'
			}
			s = strings.Repeat(string(first+rune((v-1)%26)), 1+v/26)
		}
		out = append(out, r.prefix+s)
	}
	return strings.Join(out, "\n"), nil

}
