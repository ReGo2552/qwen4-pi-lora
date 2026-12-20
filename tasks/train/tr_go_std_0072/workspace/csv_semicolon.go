package main

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"io"
)

func wireSeparatedSheet(raw string) ([]byte, error) { return []byte(raw), nil }
func ConvertSeparatedSheet(src io.Reader, dst io.Writer) error {

	var rows [][]string
	if e := json.NewDecoder(src).Decode(&rows); e != nil {
		return e
	}
	w := csv.NewWriter(dst)
	w.Comma = ','
	if e := w.WriteAll(rows); e != nil {
		return e
	}
	return w.Error()
}
func SeparatedSheet(input string) (string, error) {

	raw, err := wireSeparatedSheet(input)
	if err != nil {
		return "", err
	}
	var dst bytes.Buffer
	if err := ConvertSeparatedSheet(bytes.NewReader(raw), &dst); err != nil {
		return "", err
	}
	return dst.String(), nil
}
