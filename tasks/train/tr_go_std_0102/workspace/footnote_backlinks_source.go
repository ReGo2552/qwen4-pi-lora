package footnotebacklinks

import (
	"fmt"
	"regexp"
	"strings"
)

type article struct {
	defs map[string]string
	refs []string
}

var marker = regexp.MustCompile("\\[\\^([A-Za-z0-9-]+)\\]")

func parseFootnoteBacklinks(raw string) (article, error) {

	a := article{defs: map[string]string{}}
	for _, line := range strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n") {
		matches := marker.FindAllStringSubmatchIndex(line, -1)
		if len(matches) > 0 {
			m := matches[0]
			if m[0] == 0 && strings.HasPrefix(line[m[1]:], ":") {
				id := line[m[2]:m[3]]
				if _, ok := a.defs[id]; ok {
					return a, fmt.Errorf("duplicate %s", id)
				}
				a.defs[id] = strings.TrimSpace(line[m[1]+1:])
				continue
			}
		}
		for _, m := range matches {
			slashes := 0
			for i := m[0] - 1; i >= 0 && line[i] == '\\'; i-- {
				slashes++
			}
			if slashes == 0 {
				a.refs = append(a.refs, line[m[2]:m[3]])
			}
		}
	}
	return a, nil

}
