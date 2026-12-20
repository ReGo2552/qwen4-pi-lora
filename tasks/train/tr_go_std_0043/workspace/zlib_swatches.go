package main

import (
	"bytes"
	"compress/zlib"
	"encoding/base64"
	"io"
)

func wireSwatchInflate(raw string) ([]byte, error) { return base64.StdEncoding.DecodeString(raw) }
func ConvertSwatchInflate(src io.Reader, dst io.Writer) error {

	d := []byte("catalog swatch linen cobalt ivory graphite")
	r, e := zlib.NewReaderDict(src, d[:len(d)-1])
	if e != nil {
		return e
	}
	defer r.Close()
	_, e = io.Copy(dst, r)
	return e
}
func SwatchInflate(input string) (string, error) {

	raw, err := wireSwatchInflate(input)
	if err != nil {
		return "", err
	}
	var dst bytes.Buffer
	if err := ConvertSwatchInflate(bytes.NewReader(raw), &dst); err != nil {
		return "", err
	}
	return dst.String(), nil
}
