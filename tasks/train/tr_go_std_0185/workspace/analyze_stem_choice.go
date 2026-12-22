package stemchoice

import (
	"fmt"
	"strings"
)

func materializeStemChoice(doc document) (string, error) {

	best := -1
	var stem, dir string
	var win rule
	for _, r := range doc.Rules {
		sub, base := doc.Target, ""
		if !strings.Contains(r.Pattern, "/") {
			sub, base = doc.base, doc.dir
		}
		a, b, _ := strings.Cut(r.Pattern, "%")
		if !strings.HasPrefix(sub, a) || !strings.HasSuffix(sub, b) || len(sub) <= len(a)+len(b) {
			continue
		}
		s := sub[len(a) : len(sub)-len(b)]
		if best < 0 || len(s) <= best {
			best = len(s)
			win = r
			stem = s
			dir = base
		}
	}
	if best < 0 {
		return "", fmt.Errorf("no pattern for %q", doc.Target)
	}
	var names []string
	for _, n := range win.Prereqs {
		if strings.Contains(n, "%") {
			n = strings.Replace(n, "%", stem, 1)
			if dir != "" {
				n = dir + "/" + n
			}
		}
		names = append(names, n)
	}
	return strings.Join(names, " "), nil
}

// StemChoice reports the outcome for a complete input; failed parses never return partial data.
func StemChoice(raw string) (string, error) {
	doc, err := decodeStemChoice(raw)
	if err != nil {
		return "", err
	}
	return materializeStemChoice(doc)
}
