package debdescriptionlines

import (
	"fmt"
	"strings"
)

func DebDescriptionLines(raw string) (string, error) {

	lines := strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n")
	var result []string
	active, found := false, false
	for _, line := range lines {
		if line == "" {
			break
		}
		if line[0] == ' ' || line[0] == '\t' {
			if active {
				v := strings.TrimSpace(line)
				if v == "." {
					v = ""
				}
				result = append(result, v)
			}
			continue
		}
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			return "", fmt.Errorf("bad field")
		}
		active = strings.EqualFold(k, "Description")
		if active {
			if found {
				return "", fmt.Errorf("duplicate Description")
			}
			found = true
			result = append(result, strings.TrimSpace(v))
		}
	}
	if !found {
		return "", fmt.Errorf("no description")
	}
	return strings.Join(result, "\n"), nil

}
