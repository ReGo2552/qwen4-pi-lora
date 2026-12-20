package main

import (
	"bytes"
	"io"
	"strconv"
	"strings"
)

func wireSeparatedSizes(raw string) ([]byte, error) { return []byte(raw), nil }
func ConvertSeparatedSizes(src io.Reader, dst io.Writer) error {

	p, e := io.ReadAll(src)
	if e != nil {
		return e
	}
	if len(p) == 0 {
		return nil
	}
	chunks := bytes.Split(p, []byte{0x1e})
	if len(chunks) > 1 {
		chunks = chunks[:len(chunks)-1]
	}
	ans := make([]string, len(chunks))
	for i, chunk := range chunks {
		ans[i] = strconv.Itoa(len(chunk))
	}
	_, e = io.WriteString(dst, strings.Join(ans, ","))
	return e
}
func SeparatedSizes(input string) (string, error) {

	raw, err := wireSeparatedSizes(input)
	if err != nil {
		return "", err
	}
	var dst bytes.Buffer
	if err := ConvertSeparatedSizes(bytes.NewReader(raw), &dst); err != nil {
		return "", err
	}
	return dst.String(), nil
}
