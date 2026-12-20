package main

import (
	"bytes"
	"fmt"
	"io"
	"strconv"
	"strings"
)

func wireLiteralBytes(raw string) ([]byte, error) { return []byte(raw), nil }
func ConvertLiteralBytes(src io.Reader, dst io.Writer) error {

	b, e := io.ReadAll(src)
	if e != nil {
		return e
	}
	var out []string
	for _, v := range strings.Split(string(b), "\n") {
		v = strings.TrimSpace(v)
		if v == "" {
			continue
		}
		if v[0] != '"' && v[0] != 96 {
			return fmt.Errorf("not a string literal")
		}
		s, e := strconv.Unquote(v)
		if e != nil {
			return e
		}
		out = append(out, strconv.Itoa(len([]rune(s))))
	}
	_, e = io.WriteString(dst, strings.Join(out, ","))
	return e
}
func LiteralBytes(input string) (string, error) {

	raw, err := wireLiteralBytes(input)
	if err != nil {
		return "", err
	}
	var dst bytes.Buffer
	if err := ConvertLiteralBytes(bytes.NewReader(raw), &dst); err != nil {
		return "", err
	}
	return dst.String(), nil
}
