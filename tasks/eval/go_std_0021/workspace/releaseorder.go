package main

import (
	"bufio"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strings"
)

var versionRE = regexp.MustCompile("^([0-9]+)\\.([0-9]+)\\.([0-9]+)(-([0-9A-Za-z-]+(\\.[0-9A-Za-z-]+)*))?(\\+([0-9A-Za-z-]+(\\.[0-9A-Za-z-]+)*))?$")

func digits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

type version struct {
	raw       string
	nums, pre []string
}

func readVersion(s string) (version, error) {
	f := versionRE.FindStringSubmatch(s)
	if f == nil {
		return version{}, fmt.Errorf("bad release %q", s)
	}
	v := version{raw: s, nums: f[1:4]}
	if f[5] != "" {
		v.pre = strings.Split(f[5], ".")
	}
	for _, t := range append(append([]string(nil), v.nums...), v.pre...) {
		if digits(t) && len(t) > 1 && t[0] == '0' {
			return version{}, fmt.Errorf("leading zero")
		}
	}
	return v, nil
}
func cmpNumber(x, y string) int {
	if len(x) < len(y) {
		return -1
	}
	if len(x) > len(y) {
		return 1
	}
	return strings.Compare(x, y)
}
func cmpVersion(a, b version) int {
	for k, x := range a.nums {
		if c := cmpNumber(x, b.nums[k]); c != 0 {
			return c
		}
	}
	if len(a.pre) == 0 && len(b.pre) > 0 {
		return 1
	}
	if len(b.pre) == 0 && len(a.pre) > 0 {
		return -1
	}
	for k, x := range a.pre {
		if k == len(b.pre) {
			return 1
		}
		y := b.pre[k]
		if x == y {
			continue
		}
		xn, yn := digits(x), digits(y)
		if xn && yn {
			return strings.Compare(x, y)
		}
		if xn {
			return -1
		}
		if yn {
			return 1
		}
		return strings.Compare(x, y)
	}
	if len(b.pre) > len(a.pre) {
		return -1
	}
	return 0
}
func SortReleases(in io.Reader, out io.Writer) error {
	s := bufio.NewScanner(in)
	var all []version
	for s.Scan() {
		line := strings.TrimSpace(s.Text())
		if line == "" {
			continue
		}
		v, e := readVersion(line)
		if e != nil {
			return e
		}
		all = append(all, v)
	}
	if e := s.Err(); e != nil {
		return e
	}
	sort.SliceStable(all, func(i, j int) bool { return cmpVersion(all[i], all[j]) < 0 })
	for _, v := range all {
		if _, e := fmt.Fprintln(out, v.raw); e != nil {
			return e
		}
	}
	return nil
}
