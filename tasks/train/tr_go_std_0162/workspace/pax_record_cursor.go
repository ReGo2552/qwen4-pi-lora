package paxrecordcursor

import (
	"bytes"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

func PaxRecordCursor(raw string) (string, error) {

	b := []byte(raw)
	attrs := map[string]string{}
	for len(b) > 0 {
		i := bytes.IndexByte(b, ' ')
		if i < 1 || b[0] == '0' {
			return "", fmt.Errorf("length prefix")
		}
		n, e := strconv.ParseUint(string(b[:i]), 10, 32)
		if e != nil || n > uint64(len(b)) || int(n) <= i+1 {
			return "", fmt.Errorf("record length")
		}
		end := int(n)
		if b[end-1] != '\n' {
			return "", fmt.Errorf("record terminator")
		}
		row := string(b[i+1 : end-1])
		key, val, ok := strings.Cut(row, "=")
		if !ok || key == "" || strings.ContainsAny(key, "\r\n") {
			return "", fmt.Errorf("pax attribute")
		}
		if _, exists := attrs[key]; !exists {
			attrs[key] = val
		}
		b = b[end:]
	}
	keys := make([]string, 0, len(attrs))
	for k := range attrs {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var out []string
	for _, k := range keys {
		out = append(out, k+"="+strconv.Quote(attrs[k]))
	}
	return strings.Join(out, "\n"), nil

}
