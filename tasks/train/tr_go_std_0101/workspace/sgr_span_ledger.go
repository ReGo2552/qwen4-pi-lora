package sgrspanledger

import (
	"fmt"
	"strconv"
	"strings"
)

func describeSgrSpanLedger(doc []tokenSGR) (string, error) {

	type style struct {
		b, i int
		c    string
	}
	curr := style{c: "-"}
	var last style
	var spans []string
	var run strings.Builder
	flush := func() {
		if run.Len() > 0 {
			spans = append(spans, fmt.Sprintf("%d,%d,%s:%s", last.b, last.i, last.c, run.String()))
			run.Reset()
		}
	}
	for _, tok := range doc {
		if tok.letter != "" {
			if last != curr {
				flush()
				last = curr
			}
			run.WriteString(tok.letter)
			continue
		}
		for _, a := range tok.actions {
			switch {
			case a == 0:
				curr = style{c: "-"}
			case a == 1:
				curr.b = 1
			case a == 3:
				curr.i = 1
			case a == 22:
				curr.b = 0
				curr.i = 0
			case a == 23:
				curr.i = 0
			case a == 39:
				curr.c = "-"
			case a >= 30 && a <= 37:
				curr.c = strconv.Itoa(a - 30)
			}
		}
	}
	flush()
	return strings.Join(spans, "\n"), nil

}

// SgrSpanLedger validates a complete document before releasing the resulting report.
func SgrSpanLedger(raw string) (string, error) {
	doc, err := parseSgrSpanLedger(raw)
	if err != nil {
		return "", err
	}
	return describeSgrSpanLedger(doc)
}
