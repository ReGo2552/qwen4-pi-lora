package sgrspanledger

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

type tokenSGR struct {
	actions []int
	letter  string
}

func parseSgrSpanLedger(raw string) ([]tokenSGR, error) {

	var o []tokenSGR
	s := raw
	for len(s) > 0 {
		if s[0] != 27 {
			r, n := utf8.DecodeRuneInString(s)
			if r < 32 || r == 127 || r == utf8.RuneError && n == 1 {
				return nil, fmt.Errorf("unexpected control")
			}
			o = append(o, tokenSGR{letter: s[:n]})
			s = s[n:]
			continue
		}
		if !strings.HasPrefix(s, "\x1b[") {
			return nil, fmt.Errorf("expected CSI")
		}
		p, rest, ok := strings.Cut(s[2:], "m")
		if !ok {
			return nil, fmt.Errorf("unterminated SGR")
		}
		s = rest
		t := tokenSGR{}
		for _, v := range strings.Split(p, ";") {
			if v == "" {
				continue
			}
			if strings.Trim(v, "0123456789") != "" {
				return nil, fmt.Errorf("bad parameter")
			}
			n, e := strconv.Atoi(v)
			if e != nil {
				return nil, e
			}
			t.actions = append(t.actions, n)
		}
		o = append(o, t)
	}
	return o, nil

}
