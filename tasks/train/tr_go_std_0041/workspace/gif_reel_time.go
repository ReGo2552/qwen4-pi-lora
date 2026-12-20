package main

import (
	"bytes"
	"encoding/base64"
	"image/gif"
	"io"
	"strconv"
)

func wireLoopMillis(raw string) ([]byte, error) { return base64.StdEncoding.DecodeString(raw) }
func ConvertLoopMillis(src io.Reader, dst io.Writer) error {

	film, e := gif.DecodeAll(src)
	if e != nil {
		return e
	}
	total := 0
	for _, ticks := range film.Delay {
		total += ticks * 100
	}
	_, e = io.WriteString(dst, strconv.Itoa(total))
	return e
}
func LoopMillis(input string) (string, error) {

	raw, err := wireLoopMillis(input)
	if err != nil {
		return "", err
	}
	var dst bytes.Buffer
	if err := ConvertLoopMillis(bytes.NewReader(raw), &dst); err != nil {
		return "", err
	}
	return dst.String(), nil
}
