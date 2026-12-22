package alternativelinks

import (
	"fmt"
	"sort"
	"strings"
)

func materializeAlternativeLinks(doc document) (string, error) {

	pool := map[string]command{}
	manual := ""
	var rows []string
	for _, c := range doc {
		switch c.op {
		case "INSTALL":
			pool[c.name] = c
		case "PICK":
			if _, ok := pool[c.name]; !ok {
				return "", fmt.Errorf("unknown pick")
			}
			manual = c.name
		case "AUTO":
			manual = ""
		case "REMOVE":
			if _, ok := pool[c.name]; !ok {
				return "", fmt.Errorf("unknown removal")
			}
			delete(pool, c.name)
			if manual == c.name {
				manual = ""
			}
		case "SHOW":
			choice := manual
			mode := "manual"
			if choice == "" {
				mode = "auto"
				for k, v := range pool {
					if choice == "" || v.priority > pool[choice].priority || (v.priority == pool[choice].priority && k > choice) {
						choice = k
					}
				}
			}
			if choice == "" {
				rows = append(rows, "auto:-")
				continue
			}
			s := []string{mode + ":" + choice}
			var links []string
			for k, v := range pool[choice].slaves {
				links = append(links, k+"="+v)
			}
			sort.Strings(links)
			s = append(s, links...)
			rows = append(rows, strings.Join(s, " "))
		}
	}
	return strings.Join(rows, "\n"), nil
}

// AlternativeLinks reports the outcome for a complete input; failed parses never return partial data.
func AlternativeLinks(raw string) (string, error) {
	doc, err := decodeAlternativeLinks(raw)
	if err != nil {
		return "", err
	}
	return materializeAlternativeLinks(doc)
}
