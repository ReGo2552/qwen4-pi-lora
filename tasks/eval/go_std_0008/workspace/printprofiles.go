package main

import (
	"bufio"
	"fmt"
	"io"
	"sort"
	"strings"
)

func valid(s string) bool { return s != "" && !strings.ContainsAny(s, "[]=") }
func parseProfiles(in io.Reader) (map[string]map[string]string, error) {
	profiles := map[string]map[string]string{}
	sc := bufio.NewScanner(in)
	name := ""
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "[") {
			if !strings.HasSuffix(line, "]") {
				return nil, fmt.Errorf("unclosed section")
			}
			name = strings.TrimSpace(line[1 : len(line)-1])
			if !valid(name) {
				return nil, fmt.Errorf("bad section")
			}
			if profiles[name] == nil {
				profiles[name] = map[string]string{}
			}
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		k = strings.TrimSpace(k)
		if name == "" || !ok || !valid(k) {
			return nil, fmt.Errorf("bad setting")
		}
		profiles[name][k] = strings.TrimSpace(v)
	}
	return profiles, sc.Err()
}
func keys(m map[string]string) []string {
	var ks []string
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}
func ResolveProfiles(in io.Reader, out io.Writer) error {
	all, e := parseProfiles(in)
	if e != nil {
		return e
	}
	var names []string
	for name := range all {
		if name != "default" {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	for _, name := range names {
		r := map[string]string{}
		for k, v := range all[name] {
			r[k] = v
		}
		for k, v := range all["default"] {
			r[k] = v
		}
		for _, k := range keys(r) {
			if _, e := fmt.Fprintf(out, "%s.%s=%s\n", name, k, r[k]); e != nil {
				return e
			}
		}
	}
	return nil
}
