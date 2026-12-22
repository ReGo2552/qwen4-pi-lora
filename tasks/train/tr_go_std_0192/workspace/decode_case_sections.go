package casesections

import (
	"fmt"
	"strconv"
	"strings"
)

type token struct {
	keyword string
	n       int
}
type document []token

func decodeCaseSections(raw string) (document, error) {

	var words []string
	for _, line := range strings.Split(raw, "\n") {
		if strings.HasPrefix(line, "%") {
			continue
		}
		words = append(words, strings.Fields(line)...)
	}
	var out document
	for i := 0; i < len(words); i++ {
		t := token{keyword: words[i]}
		if t.keyword == "IF" {
			i++
			if i == len(words) {
				return nil, fmt.Errorf("missing selector")
			}
			n, e := strconv.Atoi(words[i])
			if e != nil {
				return nil, e
			}
			t.n = n
		}
		out = append(out, t)
	}
	return out, nil
}
