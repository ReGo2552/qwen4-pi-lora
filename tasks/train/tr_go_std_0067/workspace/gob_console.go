package main

import (
	"bytes"
	"encoding/base64"
	"encoding/gob"
	"fmt"
	"io"
	"strings"
)

func wireConsoleGob(raw string) ([]byte, error) { return base64.StdEncoding.DecodeString(raw) }
func ConvertConsoleGob(src io.Reader, dst io.Writer) error {

	type Dial struct {
		Name string
		N    int
		Lit  bool
	}
	dec := gob.NewDecoder(src)
	var rows []string
	var d Dial
	for {
		e := dec.Decode(&d)
		if e == io.EOF {
			break
		}
		if e != nil {
			return e
		}
		lamp := "off"
		if d.Lit {
			lamp = "on"
		}
		rows = append(rows, fmt.Sprintf("%s:%d:%s", d.Name, d.N, lamp))
	}
	_, e := io.WriteString(dst, strings.Join(rows, "\n"))
	return e
}
func ConsoleGob(input string) (string, error) {

	raw, err := wireConsoleGob(input)
	if err != nil {
		return "", err
	}
	var dst bytes.Buffer
	if err := ConvertConsoleGob(bytes.NewReader(raw), &dst); err != nil {
		return "", err
	}
	return dst.String(), nil
}
