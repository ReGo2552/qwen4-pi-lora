package sniffandkeep

import (
	"bytes"
	"encoding/hex"
	"io"
	"net/http"
	"strings"
	"testing/iotest"
)

func SniffReader(r io.Reader) (string, io.Reader, error) {
	prefix := make([]byte, 512)
	n, e := io.ReadFull(r, prefix)
	if e != nil && e != io.ErrUnexpectedEOF && e != io.EOF {
		return "", nil, e
	}
	prefix = prefix[:n]
	return http.DetectContentType(prefix), io.MultiReader(r, bytes.NewReader(prefix)), nil
}

// SniffAndKeep is the entry point used by the local smoke tests.
func SniffAndKeep(raw string) (string, error) {

	b, e := hex.DecodeString(strings.TrimSpace(raw))
	if e != nil {
		return "", e
	}
	mt, r, e := SniffReader(iotest.OneByteReader(bytes.NewReader(b)))
	if e != nil {
		return "", e
	}
	full, e := io.ReadAll(r)
	if e != nil {
		return "", e
	}
	return mt + "|" + hex.EncodeToString(full), nil
}
