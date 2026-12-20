package main

import (
	"bytes"
	"encoding/ascii85"
	"encoding/hex"
	"io"
)

func wireSpoolHex(raw string) ([]byte, error) { return []byte(raw), nil }
func ConvertSpoolHex(src io.Reader, dst io.Writer) error {

	data, err := io.ReadAll(src)
	if err != nil {
		return err
	}
	plain := make([]byte, len(data)*4+4)
	n, _, err := ascii85.Decode(plain, data, false)
	if err != nil {
		return err
	}
	_, err = io.WriteString(dst, hex.EncodeToString(plain[:n]))
	return err
}
func SpoolHex(input string) (string, error) {

	raw, err := wireSpoolHex(input)
	if err != nil {
		return "", err
	}
	var dst bytes.Buffer
	if err := ConvertSpoolHex(bytes.NewReader(raw), &dst); err != nil {
		return "", err
	}
	return dst.String(), nil
}
