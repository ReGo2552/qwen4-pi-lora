package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
)

func wireMessageEntries(raw string) ([]byte, error) { return []byte(raw), nil }
func ConvertMessageEntries(src io.Reader, dst io.Writer) error {

	b, e := io.ReadAll(src)
	if e != nil {
		return e
	}
	out := make([]string, 0)
	var text strings.Builder
	open := false
	flush := func() {
		if open && text.Len() > 0 {
			out = append(out, text.String())
			text.Reset()
			open = false
		}
	}
	for _, raw := range strings.Split(string(b), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" {
			flush()
			continue
		}
		if strings.HasPrefix(line, "msgstr ") {
			flush()
			open = true
			line = strings.TrimSpace(line[7:])
		}
		if !open || len(line) < 2 || line[0] != '"' {
			return fmt.Errorf("invalid translation record")
		}
		v, e := strconv.Unquote(line)
		if e != nil {
			return e
		}
		text.WriteString(v)
	}
	flush()
	v, e := json.Marshal(out)
	if e != nil {
		return e
	}
	_, e = dst.Write(v)
	return e
}
func MessageEntries(input string) (string, error) {

	raw, err := wireMessageEntries(input)
	if err != nil {
		return "", err
	}
	var dst bytes.Buffer
	if err := ConvertMessageEntries(bytes.NewReader(raw), &dst); err != nil {
		return "", err
	}
	return dst.String(), nil
}
