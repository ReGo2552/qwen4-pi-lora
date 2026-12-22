package argumentuses

import (
	"fmt"
	"strconv"
)

type arg struct {
	pos  int
	kind string
}
type document []arg

func number(s string, i *int) (int, bool) {
	start := *i
	for *i < len(s) && s[*i] >= '0' && s[*i] <= '9' {
		(*i)++
	}
	if start == *i {
		return 0, false
	}
	v, e := strconv.Atoi(s[start:*i])
	if e != nil {
		return -1, true
	}
	return v, true
}
func position(s string, i *int) (int, error) {
	start := *i
	n, ok := number(s, i)
	if ok && *i < len(s) && s[*i] == '$' {
		(*i)++
		if n < 1 || n >= 999 {
			return 0, fmt.Errorf("bad index")
		}
		return n, nil
	}
	*i = start
	return 0, nil
}
func decodeArgumentUses(raw string) (document, error) {

	var out document
	for i := 0; i < len(raw); {
		if raw[i] != '%' {
			i++
			continue
		}
		i++
		if i < len(raw) && raw[i] == '%' {
			i++
			continue
		}
		pos, e := position(raw, &i)
		if e != nil {
			return nil, e
		}
		var stars []arg
		for part := 0; part < 2; part++ {
			if part == 1 {
				if i == len(raw) || raw[i] != '.' {
					break
				}
				i++
			}
			if i < len(raw) && raw[i] == '*' {
				i++
				p, e := position(raw, &i)
				if e != nil {
					return nil, e
				}
				stars = append(stars, arg{p, "int"})
			} else {
				number(raw, &i)
			}
		}
		if i >= len(raw) {
			return nil, fmt.Errorf("no verb")
		}
		kind := map[byte]string{'s': "str", 'd': "int", 'f': "float"}[raw[i]]
		i++
		if kind == "" {
			return nil, fmt.Errorf("unknown verb")
		}
		out = append(out, stars...)
		out = append(out, arg{pos, kind})
	}
	return out, nil
}
