package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
)

type formPiece struct{ Name, Filename, Text string }

func MakeProofForm(dst io.Writer, fs []formPiece) (string, error) {
	w := multipart.NewWriter(dst)
	for _, f := range fs {
		if f.Name == "" {
			return "", fmt.Errorf("empty part name")
		}
		var p io.Writer
		var e error
		if f.Filename != "" {
			p, e = w.CreateFormFile(f.Name, f.Name)
		} else {
			p, e = w.CreateFormField(f.Name)
		}
		if e != nil {
			return "", e
		}
		if _, e = io.WriteString(p, f.Text); e != nil {
			return "", e
		}
	}
	return w.Boundary(), w.Close()
}
func wireProofParts(raw string) ([]byte, error) { return []byte(raw), nil }
func ConvertProofParts(src io.Reader, dst io.Writer) error {

	var fields []formPiece
	if e := json.NewDecoder(src).Decode(&fields); e != nil {
		return e
	}
	var raw bytes.Buffer
	boundary, e := MakeProofForm(&raw, fields)
	if e != nil {
		return e
	}
	reader := multipart.NewReader(&raw, boundary)
	out := make([][3]string, 0, len(fields))
	for {
		p, e := reader.NextPart()
		if e == io.EOF {
			break
		}
		if e != nil {
			return e
		}
		b, e := io.ReadAll(p)
		if e != nil {
			return e
		}
		out = append(out, [3]string{p.FormName(), p.FileName(), string(b)})
	}
	data, e := json.Marshal(out)
	if e != nil {
		return e
	}
	_, e = dst.Write(data)
	return e
}
func ProofParts(input string) (string, error) {

	raw, err := wireProofParts(input)
	if err != nil {
		return "", err
	}
	var dst bytes.Buffer
	if err := ConvertProofParts(bytes.NewReader(raw), &dst); err != nil {
		return "", err
	}
	return dst.String(), nil
}
