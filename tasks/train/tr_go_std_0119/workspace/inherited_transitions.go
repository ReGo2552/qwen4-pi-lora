package inheritedtransitions

import (
	"fmt"
	"strings"
)

func describeInheritedTransitions(doc []message) (string, error) {

	parents := map[string]string{}
	init := map[string]string{}
	edges := map[[2]string]string{}
	leaf := ""
	var visited []string
	descend := func(n string) string {
		if init[n] != "" {
			n = init[n]
		}
		return n
	}
	for _, m := range doc {
		t := m.text
		if leaf != "" && m.verb != "DO" {
			return "", fmt.Errorf("chart frozen after START")
		}
		switch m.verb {
		case "NODE":
			if t[0] == "-" || parents[t[0]] != "" || t[1] != "-" && parents[t[1]] == "" {
				return "", fmt.Errorf("bad node")
			}
			parents[t[0]] = t[1]
		case "INIT":
			if parents[t[0]] == "" || parents[t[1]] != t[0] || init[t[0]] != "" {
				return "", fmt.Errorf("bad initial child")
			}
			init[t[0]] = t[1]
		case "EDGE":
			k := [2]string{t[0], t[1]}
			if parents[t[0]] == "" || parents[t[2]] == "" || edges[k] != "" {
				return "", fmt.Errorf("bad transition")
			}
			edges[k] = t[2]
		case "START":
			if parents[t[0]] == "" {
				return "", fmt.Errorf("unknown start")
			}
			leaf = descend(t[0])
			visited = append(visited, leaf)
		case "DO":
			if leaf == "" {
				return "", fmt.Errorf("not started")
			}
			for n := leaf; n != "-"; n = parents[n] {
				if target := edges[[2]string{n, t[0]}]; target != "" {
					leaf = descend(target)
					break
				}
			}
			visited = append(visited, leaf)
		}
	}
	if leaf == "" {
		return "", fmt.Errorf("no starting state")
	}
	return strings.Join(visited, " "), nil

}

// InheritedTransitions validates a complete document before releasing the resulting report.
func InheritedTransitions(raw string) (string, error) {
	doc, err := parseInheritedTransitions(raw)
	if err != nil {
		return "", err
	}
	return describeInheritedTransitions(doc)
}
