package ogglacebook

import (
	"fmt"
	"strconv"
	"strings"
)

func describeOggLaceBook(doc []page) (string, error) {

	var sizes []string
	pending := false
	total := 0
	for _, p := range doc {
		if p.continuation != pending {
			return "", fmt.Errorf("continued flag mismatch")
		}
		for _, n := range p.segments {
			total += int(n)
			pending = n == 255
			if !pending {
				sizes = append(sizes, strconv.Itoa(total))
				total = int(n)
			}
		}
	}
	if pending {
		return "", fmt.Errorf("incomplete packet")
	}
	return strings.Join(sizes, ","), nil

}

// OggLaceBook validates a complete document before releasing the resulting report.
func OggLaceBook(raw string) (string, error) {
	doc, err := parseOggLaceBook(raw)
	if err != nil {
		return "", err
	}
	return describeOggLaceBook(doc)
}
