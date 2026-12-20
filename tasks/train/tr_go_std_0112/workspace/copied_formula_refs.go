package copiedformularefs

import (
	"fmt"
	"strconv"
	"strings"
)

func describeCopiedFormulaRefs(doc formula) (string, error) {

	var b strings.Builder
	s := doc.body
	quoted := false
	for i := 0; i < len(s); {
		if s[i] == '"' {
			b.WriteByte(s[i])
			i++
			if quoted && i < len(s) && s[i] == '"' {
				b.WriteByte(s[i])
				i++
				continue
			}
			quoted = !quoted
			continue
		}
		if !quoted && (i == 0 || !nameByte(s[i-1])) {
			m := address.FindStringSubmatch(s[i:])
			if m != nil {
				end := i + len(m[0])
				if end == len(s) || !nameByte(s[end]) {
					col := 0
					for _, c := range m[2] {
						col = col*26 + int(c-'A') + 1
					}
					row, e := strconv.ParseInt(m[4], 10, 64)
					if col <= 16384 && e == nil && row <= 1048576 {
						if m[1] == "" {
							col += doc.dx
						}
						if m[1] == "" {
							row += int64(doc.dy)
						}
						if col < 1 || col > 16384 || row < 1 || row > 1048576 {
							b.WriteString("#REF!")
						} else {
							fmt.Fprintf(&b, "%s%s%s%d", m[1], letters(col), m[3], row)
						}
						i = end
						continue
					}
				}
			}
		}
		b.WriteByte(s[i])
		i++
	}
	if quoted {
		return "", fmt.Errorf("unclosed formula string")
	}
	return b.String(), nil

}

// CopiedFormulaRefs validates a complete document before releasing the resulting report.
func CopiedFormulaRefs(raw string) (string, error) {
	doc, err := parseCopiedFormulaRefs(raw)
	if err != nil {
		return "", err
	}
	return describeCopiedFormulaRefs(doc)
}
