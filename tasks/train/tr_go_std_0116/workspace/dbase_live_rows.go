package dbaseliverows

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

func describeDbaseLiveRows(doc table) (string, error) {

	var fields []column
	for _, name := range doc.selected {
		col, ok := doc.columns[name]
		if !ok {
			return "", fmt.Errorf("field %s is missing", name)
		}
		fields = append(fields, col)
	}
	rows := make([][]string, 0)
	for _, raw := range doc.rows {
		if raw[0] == '*' {
			continue
		}
		if raw[0] != ' ' {
			return "", fmt.Errorf("invalid delete flag")
		}
		var out []string
		for _, f := range fields {
			v := strings.TrimSpace(string(raw[f.off : f.off+f.n]))
			if f.kind == 'N' {
				v = strings.TrimSpace(v)
				if v != "" {
					n, e := strconv.ParseInt(v, 10, 64)
					if e != nil {
						return "", e
					}
					v = strconv.FormatInt(n, 10)
				}
			}
			out = append(out, v)
		}
		rows = append(rows, out)
	}
	b, e := json.Marshal(rows)
	return string(b), e

}

// DbaseLiveRows validates a complete document before releasing the resulting report.
func DbaseLiveRows(raw string) (string, error) {
	doc, err := parseDbaseLiveRows(raw)
	if err != nil {
		return "", err
	}
	return describeDbaseLiveRows(doc)
}
