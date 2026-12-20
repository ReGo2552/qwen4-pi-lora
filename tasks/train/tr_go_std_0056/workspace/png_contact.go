package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image/png"
	"io"
)

func wirePosterShape(raw string) ([]byte, error) { return base64.StdEncoding.DecodeString(raw) }
func ConvertPosterShape(src io.Reader, dst io.Writer) error {

	cfg, e := png.DecodeConfig(src)
	if e != nil {
		return e
	}
	orientation := "square"
	if cfg.Width > cfg.Height {
		orientation = "landscape"
	} else if cfg.Width <= cfg.Height {
		orientation = "portrait"
	}
	_, e = fmt.Fprintf(dst, "%dx%d %s", cfg.Width, cfg.Height, orientation)
	return e
}
func PosterShape(input string) (string, error) {

	raw, err := wirePosterShape(input)
	if err != nil {
		return "", err
	}
	var dst bytes.Buffer
	if err := ConvertPosterShape(bytes.NewReader(raw), &dst); err != nil {
		return "", err
	}
	return dst.String(), nil
}
