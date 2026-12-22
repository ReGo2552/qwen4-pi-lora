package hatchords

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// HatChords is the entry point used by the local smoke tests.
func HatChords(raw string) (string, error) {

	var d struct {
		Bindings []string
		Frames   [][]int
	}
	if e := json.Unmarshal([]byte(raw), &d); e != nil {
		return "", e
	}
	pat := regexp.MustCompile("^([A-Za-z][A-Za-z0-9_-]*)=h([0-9]+)\\.([0-9]+)$")
	type bind struct {
		name      string
		hat, mask int
	}
	var bindings []bind
	seen := map[string]bool{}
	for _, s := range d.Bindings {
		m := pat.FindStringSubmatch(s)
		if m == nil || seen[m[1]] {
			return "", fmt.Errorf("bad binding")
		}
		hat, e := strconv.Atoi(m[2])
		mask, f := strconv.Atoi(m[3])
		if e != nil || f != nil || hat > 15 || mask < 1 || mask > 15 {
			return "", fmt.Errorf("binding limits")
		}
		seen[m[1]] = true
		bindings = append(bindings, bind{m[1], hat, mask})
	}
	var out []string
	for _, frame := range d.Frames {
		for _, v := range frame {
			if v < 0 || v > 15 {
				return "", fmt.Errorf("invalid hat value")
			}
		}
		var hits []string
		for _, b := range bindings {
			if b.hat < len(frame) && frame[b.hat] == b.mask {
				hits = append(hits, b.name)
			}
		}
		s := strings.Join(hits, "+")
		if s == "" {
			s = "-"
		}
		out = append(out, s)
	}
	return strings.Join(out, "\n"), nil
}
