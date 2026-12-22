package tapemarks

import (
	"strings"
)

func materializeTapeMarks(doc document) (string, error) {

	pos := 0
	var out []string
	for _, c := range doc.ops {
		switch c.k {
		case "READ":
			if pos == len(doc.tape) {
				out = append(out, "EOT")
				continue
			}
			s := doc.tape[pos]
			pos++
			if s == "|" {
				s = "EOF"
			}
			out = append(out, s)
		case "FSF":
			need := c.n
			for need > 0 && pos < len(doc.tape) {
				if doc.tape[pos] == "|" {
					need--
					if need == 0 {
						break
					}
				}
				pos++
			}
		case "BSR":
			pos = max(0, pos-c.n)
		case "REW":
			pos = 0
		}
	}
	return strings.Join(out, " "), nil
}

// TapeMarks reports the outcome for a complete input; failed parses never return partial data.
func TapeMarks(raw string) (string, error) {
	doc, err := decodeTapeMarks(raw)
	if err != nil {
		return "", err
	}
	return materializeTapeMarks(doc)
}
