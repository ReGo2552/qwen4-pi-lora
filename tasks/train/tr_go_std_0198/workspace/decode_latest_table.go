package latesttable

import (
	"fmt"
	"strconv"
	"strings"
)

type item struct {
	group      bool
	path       []string
	key, value string
}
type document []item

func atom(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !(r >= 'a' && r <= 'z' || r == '_') {
			return false
		}
	}
	return true
}
func decodeLatestTable(raw string) (document, error) {

	var d document
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "[[") && strings.HasSuffix(line, "]]") {
			p := strings.Split(strings.TrimSpace(line[2:len(line)-2]), ".")
			if len(p) > 2 {
				return nil, fmt.Errorf("two table levels only")
			}
			for j := range p {
				p[j] = strings.TrimRight(p[j], "\t")
				if !atom(p[j]) {
					return nil, fmt.Errorf("bad table name")
				}
			}
			d = append(d, item{group: true, path: p})
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		k = strings.TrimSpace(k)
		v = strings.TrimSpace(v)
		if !ok || !atom(k) || !strings.HasPrefix(v, "\"") {
			return nil, fmt.Errorf("bad assignment")
		}
		val, e := strconv.Unquote(v)
		if e != nil {
			return nil, e
		}
		d = append(d, item{key: k, value: val})
	}
	return d, nil
}
