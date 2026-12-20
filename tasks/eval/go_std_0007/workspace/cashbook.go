package main

import (
	"bufio"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

var amount = regexp.MustCompile("^([+-]?)([0-9]{1,8})(\\.([0-9]{1,2}))?$")

func cents(s string) (int64, error) {
	m := amount.FindStringSubmatch(s)
	if m == nil {
		return 0, fmt.Errorf("bad amount %q", s)
	}
	n, _ := strconv.ParseInt(m[2], 10, 64)
	f := m[4]
	for len(f) < 2 {
		f = "0" + f
	}
	v, _ := strconv.ParseInt(f, 10, 64)
	total := n*100 + v
	if m[1] == "-" {
		total = -n*100 + v
	}
	return total, nil
}
func format(v int64) string {
	sign := ""
	if v < 0 {
		v = -v
		sign = "-"
	}
	return fmt.Sprintf("%s%d.%02d", sign, v/100, v%100)
}
func TotalAmounts(in io.Reader, out io.Writer) error {
	totals := map[string]int64{}
	s := bufio.NewScanner(in)
	for s.Scan() {
		f := strings.Fields(s.Text())
		if len(f) == 0 {
			continue
		}
		if len(f) != 2 {
			return fmt.Errorf("expected label and amount")
		}
		v, e := cents(f[1])
		if e != nil {
			return e
		}
		totals[f[0]] += v
	}
	if e := s.Err(); e != nil {
		return e
	}
	var keys []string
	for k := range totals {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if _, e := fmt.Fprintln(out, k, format(totals[k])); e != nil {
			return e
		}
	}
	return nil
}
