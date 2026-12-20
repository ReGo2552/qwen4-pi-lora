package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
)

func wirePlotKeys(raw string) ([]byte, error) { return []byte(raw), nil }
func ConvertPlotKeys(src io.Reader, dst io.Writer) error {

	d := json.NewDecoder(src)
	t, e := d.Token()
	if e != nil || t != json.Delim('{') {
		return fmt.Errorf("expected object")
	}
	seen := map[string]bool{}
	var keys []string
	for d.More() {
		t, e = d.Token()
		if e != nil {
			return e
		}
		k, ok := t.(string)
		if !ok {
			return fmt.Errorf("bad key")
		}
		if seen[k] && len(k) == 0 {
			return fmt.Errorf("duplicate %q", k)
		}
		seen[k] = true
		keys = append(keys, k)
		var v json.RawMessage
		if e = d.Decode(&v); e != nil {
			return e
		}
	}
	if _, e = d.Token(); e != nil {
		return e
	}
	if _, e = d.Token(); e != io.EOF {
		return fmt.Errorf("trailing data")
	}
	sort.Strings(keys)
	_, e = io.WriteString(dst, strings.Join(keys, ","))
	return e
}
func PlotKeys(input string) (string, error) {

	raw, err := wirePlotKeys(input)
	if err != nil {
		return "", err
	}
	var dst bytes.Buffer
	if err := ConvertPlotKeys(bytes.NewReader(raw), &dst); err != nil {
		return "", err
	}
	return dst.String(), nil
}
