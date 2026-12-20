package main

import (
	"bytes"
	"fmt"
	"io"
	"strings"
	"time"
)

func wireSnapOffsets(raw string) ([]byte, error) { return []byte(raw), nil }
func ConvertSnapOffsets(src io.Reader, dst io.Writer) error {

	b, e := io.ReadAll(src)
	if e != nil {
		return e
	}
	var vals []string
	for _, l := range strings.Split(string(b), "\n") {
		s := strings.TrimSpace(l)
		if s != "" {
			vals = append(vals, s)
		}
	}
	if len(vals) == 0 {
		return fmt.Errorf("missing grid")
	}
	step, e := time.ParseDuration(vals[0])
	if e != nil || step <= 0 {
		return fmt.Errorf("invalid grid")
	}
	out := make([]string, 0, len(vals)-1)
	for _, s := range vals[1:] {
		d, e := time.ParseDuration(s)
		if e != nil {
			return e
		}
		out = append(out, d.Truncate(step).String())
	}
	_, e = io.WriteString(dst, strings.Join(out, "\n"))
	return e
}
func SnapOffsets(input string) (string, error) {

	raw, err := wireSnapOffsets(input)
	if err != nil {
		return "", err
	}
	var dst bytes.Buffer
	if err := ConvertSnapOffsets(bytes.NewReader(raw), &dst); err != nil {
		return "", err
	}
	return dst.String(), nil
}
