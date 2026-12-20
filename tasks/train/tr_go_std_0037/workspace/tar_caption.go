package main

import (
	"archive/tar"
	"bytes"
	"encoding/base64"
	"fmt"
	"io"
)

func wireLatestCaption(raw string) ([]byte, error) { return base64.StdEncoding.DecodeString(raw) }
func ConvertLatestCaption(src io.Reader, dst io.Writer) error {

	tr := tar.NewReader(src)
	var data []byte
	seen := false
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		if h.Name != "caption.txt" || h.Typeflag != tar.TypeReg {
			continue
		}
		b, err := io.ReadAll(tr)
		if err != nil {
			return err
		}
		if !seen {
			data = b
		}
		seen = true
	}
	if !seen {
		return fmt.Errorf("caption absent")
	}
	_, err := dst.Write(data)
	return err
}
func LatestCaption(input string) (string, error) {

	raw, err := wireLatestCaption(input)
	if err != nil {
		return "", err
	}
	var dst bytes.Buffer
	if err := ConvertLatestCaption(bytes.NewReader(raw), &dst); err != nil {
		return "", err
	}
	return dst.String(), nil
}
