package inventorytargets

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// InventoryTargets is the entry point used by the local smoke tests.
func InventoryTargets(raw string) (string, error) {

	role, body, ok := strings.Cut(raw, "\n")
	if !ok || !strings.Contains(role, ":") {
		return "", fmt.Errorf("domain role required")
	}
	pat := regexp.MustCompile("^([^[:space:]]+)\\s+(\\S+:\\S+)\\s+([-+]?[0-9]+)\\s+(\\S+)\\s+(.+)$")
	var out []string
	for _, line := range strings.Split(body, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		m := pat.FindStringSubmatch(strings.TrimSpace(line))
		if m == nil {
			return "", fmt.Errorf("invalid inventory row")
		}
		if _, e := strconv.Atoi(m[3]); e != nil {
			return "", e
		}
		if role != m[2] {
			continue
		}
		uri, disp := m[4], m[5]
		if strings.HasSuffix(uri, "$") {
			uri = strings.ReplaceAll(uri, "$", m[1])
		}
		if disp == "-" {
			disp = m[1]
		}
		out = append(out, disp+" -> "+uri)
	}
	return strings.Join(out, "\n"), nil
}
