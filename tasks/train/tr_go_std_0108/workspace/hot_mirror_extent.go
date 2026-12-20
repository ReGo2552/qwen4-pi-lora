package hotmirrorextent

import (
	"fmt"
	"strings"
)

func describeHotMirrorExtent(doc []message) (string, error) {

	if len(doc) == 0 || doc[0].verb != "VOL" {
		return "", fmt.Errorf("volume header required")
	}
	type block struct {
		disk      string
		off, prio int
	}
	sectors := make([]block, doc[0].number[0])
	var reports []string
	for _, m := range doc[1:] {
		if m.verb == "VOL" {
			return "", fmt.Errorf("unexpected volume")
		}
		start, n := m.number[0], m.number[1]
		if start+n > len(sectors) {
			return "", fmt.Errorf("extent out of bounds")
		}
		if m.verb == "MAP" {
			for i := 0; i < n; i++ {
				old := sectors[start+i]
				if old.disk == "" || m.number[4] < old.prio {
					sectors[start+i] = block{m.text[2], m.number[3] + i, m.number[4]}
				}
			}
			continue
		}
		row := sectors[start : start+n]
		var parts []string
		for i := 0; i < len(row); {
			first := row[i]
			j := i + 1
			for j < len(row) && row[j].disk == first.disk && (first.disk == "" || row[j].off == first.off+j-i) {
				j++
			}
			name := "-"
			if first.disk != "" {
				name = fmt.Sprintf("%s@%d", first.disk, first.off)
			}
			parts = append(parts, fmt.Sprintf("%s+%d", name, j-i))
			i = j
		}
		reports = append(reports, strings.Join(parts, " "))
	}
	return strings.Join(reports, "\n"), nil

}

// HotMirrorExtent validates a complete document before releasing the resulting report.
func HotMirrorExtent(raw string) (string, error) {
	doc, err := parseHotMirrorExtent(raw)
	if err != nil {
		return "", err
	}
	return describeHotMirrorExtent(doc)
}
