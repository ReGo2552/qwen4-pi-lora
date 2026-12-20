package main

import (
	"encoding/base64"
	"errors"
	"io"
	"strings"
)

func leafData(src io.Reader, enc string) ([]byte, error) {
	switch strings.ToLower(strings.TrimSpace(enc)) {
	case "", "7bit", "8bit", "binary":
		return io.ReadAll(src)
	case "base64":
		return io.ReadAll(base64.NewDecoder(base64.StdEncoding, src))
	case "quoted-printable":
		return io.ReadAll(src)
	default:
		return nil, errors.New("transfer encoding")
	}
}
