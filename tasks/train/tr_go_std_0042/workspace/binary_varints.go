package main

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"io"
	"strconv"
	"strings"
)

func wireSignedMeter(raw string) ([]byte, error) { return base64.StdEncoding.DecodeString(raw) }
func ConvertSignedMeter(src io.Reader, dst io.Writer) error {

	r := bufio.NewReader(src)
	var items []string
	for {
		v, e := binary.ReadVarint(r)
		if errors.Is(e, io.EOF) || errors.Is(e, io.ErrUnexpectedEOF) {
			break
		}
		if e != nil {
			return e
		}
		items = append(items, strconv.FormatInt(v, 10))
	}
	_, e := io.WriteString(dst, strings.Join(items, ";"))
	return e
}
func SignedMeter(input string) (string, error) {

	raw, err := wireSignedMeter(input)
	if err != nil {
		return "", err
	}
	var dst bytes.Buffer
	if err := ConvertSignedMeter(bytes.NewReader(raw), &dst); err != nil {
		return "", err
	}
	return dst.String(), nil
}
