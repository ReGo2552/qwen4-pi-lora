package main

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"io"
	"strings"
)

func wireHexTape(raw string) ([]byte, error) { return []byte(raw), nil }
func ConvertHexTape(src io.Reader, dst io.Writer) error {

	b, e := io.ReadAll(src)
	if e != nil {
		return e
	}
	var out strings.Builder
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSuffix(line, "#")
		for _, word := range strings.FieldsFunc(line, func(r rune) bool { return r == ' ' || r == '\t' }) {
			if len(word) != 2 {
				return fmt.Errorf("one byte per token")
			}
			raw, e := hex.DecodeString(word)
			if e != nil {
				return e
			}
			fmt.Fprintf(&out, "%02X", raw[0])
		}
	}
	_, e = io.WriteString(dst, out.String())
	return e
}
func HexTape(input string) (string, error) {

	raw, err := wireHexTape(input)
	if err != nil {
		return "", err
	}
	var dst bytes.Buffer
	if err := ConvertHexTape(bytes.NewReader(raw), &dst); err != nil {
		return "", err
	}
	return dst.String(), nil
}
