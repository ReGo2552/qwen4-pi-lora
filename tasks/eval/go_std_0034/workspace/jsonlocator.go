package main

import (
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
)

func tokenText(s string) (string, error) {
	var b strings.Builder
	for j := 0; j < len(s); j++ {
		if s[j] != '~' {
			b.WriteByte(s[j])
			continue
		}
		if j++; j == len(s) {
			return "", fmt.Errorf("dangling escape")
		}
		switch s[j] {
		case '0':
			b.WriteByte('~')
		case '1':
			b.WriteByte('/')
		default:
			return "", fmt.Errorf("invalid escape")
		}
	}
	return strings.ReplaceAll(b.String(), "~1", "/"), nil
}
func LocateValue(in io.Reader, out io.Writer) error {
	d := json.NewDecoder(in)
	d.UseNumber()
	var env map[string]any
	if e := d.Decode(&env); e != nil {
		return e
	}
	v, ok := env["doc"]
	if !ok {
		return fmt.Errorf("missing doc")
	}
	p, ok := env["pointer"].(string)
	if !ok {
		return fmt.Errorf("missing pointer")
	}
	if p != "" {
		if p[0] != '/' {
			return fmt.Errorf("not a pointer")
		}
		for _, raw := range strings.Split(p[1:], "/") {
			k, e := tokenText(raw)
			if e != nil {
				return e
			}
			switch node := v.(type) {
			case map[string]any:
				v, ok = node[k]
				if !ok {
					return fmt.Errorf("missing key")
				}
			case []any:
				if k == "" || (len(k) > 1 && k[0] == '0') {
					return fmt.Errorf("bad index")
				}
				for _, c := range k {
					if c < '0' || c > '9' {
						return fmt.Errorf("bad index")
					}
				}
				i, e := strconv.Atoi(k)
				if e != nil || i >= len(node) {
					return fmt.Errorf("index outside array")
				}
				v = node[i]
			default:
				return fmt.Errorf("not a container")
			}
		}
	}
	return json.NewEncoder(out).Encode(v)
}
