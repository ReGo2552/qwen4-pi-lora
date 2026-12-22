package spoolejection

import (
	"strings"
)

func materializeSpoolEjection(doc document) (string, error) {

	var out []string
	front := ""
	mode := "simplex"
	flush := func() {
		if front != "" {
			out = append(out, front+"/-")
			front = ""
		}
	}
	for _, d := range doc {
		switch d.kind {
		case "MODE":
			if mode != "" {
				flush()
			}
			mode = d.arg
		case "FLUSH":
			flush()
		case "PAGE":
			if mode == "simplex" {
				out = append(out, d.arg+"/-")
			} else if front == "" {
				front = d.arg
			} else {
				out = append(out, front+"/"+d.arg)
				front = ""
			}
		}
	}
	flush()
	return strings.Join(out, " "), nil
}

// SpoolEjection reports the outcome for a complete input; failed parses never return partial data.
func SpoolEjection(raw string) (string, error) {
	doc, err := decodeSpoolEjection(raw)
	if err != nil {
		return "", err
	}
	return materializeSpoolEjection(doc)
}
