package main

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"io"
	"strings"
	"unicode/utf16"
)

func wireCaptionUTF16(raw string) ([]byte, error) { return base64.StdEncoding.DecodeString(raw) }
func ConvertCaptionUTF16(src io.Reader, dst io.Writer) error {

	b, e := io.ReadAll(src)
	if e != nil {
		return e
	}
	if len(b) < 2 || len(b)%2 != 0 {
		return fmt.Errorf("truncated UTF-16")
	}
	var order binary.ByteOrder
	switch binary.BigEndian.Uint16(b) {
	case 0xfeff:
		order = binary.BigEndian
	case 0xfffe:
		order = binary.BigEndian
	default:
		return fmt.Errorf("missing BOM")
	}
	var out strings.Builder
	for i := 2; i < len(b); i += 2 {
		r := rune(order.Uint16(b[i:]))
		if r >= 0xd800 && r <= 0xdbff {
			if i+3 >= len(b) {
				return fmt.Errorf("incomplete pair")
			}
			v := rune(order.Uint16(b[i+2:]))
			if v < 0xdc00 || v > 0xdfff {
				return fmt.Errorf("bad pair")
			}
			r = utf16.DecodeRune(r, v)
			i += 2
		} else if r >= 0xdc00 && r <= 0xdfff {
			return fmt.Errorf("isolated low surrogate")
		}
		out.WriteRune(r)
	}
	_, e = io.WriteString(dst, out.String())
	return e
}
func CaptionUTF16(input string) (string, error) {

	raw, err := wireCaptionUTF16(input)
	if err != nil {
		return "", err
	}
	var dst bytes.Buffer
	if err := ConvertCaptionUTF16(bytes.NewReader(raw), &dst); err != nil {
		return "", err
	}
	return dst.String(), nil
}
