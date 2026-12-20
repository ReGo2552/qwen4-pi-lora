package main

import (
	"bytes"
	"compress/lzw"
	"encoding/base64"
	"io"
)

func wireLabelLZW(raw string) ([]byte, error) { return base64.StdEncoding.DecodeString(raw) }
func ConvertLabelLZW(src io.Reader, dst io.Writer) error {

	r := lzw.NewReader(src, lzw.LSB, 8)
	defer r.Close()
	_, e := io.Copy(dst, r)
	return e
}
func LabelLZW(input string) (string, error) {

	raw, err := wireLabelLZW(input)
	if err != nil {
		return "", err
	}
	var dst bytes.Buffer
	if err := ConvertLabelLZW(bytes.NewReader(raw), &dst); err != nil {
		return "", err
	}
	return dst.String(), nil
}
