package intltextchunk

import (
	"bytes"
	"compress/zlib"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"unicode/utf8"
)

// IntlTextChunk is the entry point used by the local smoke tests.
func IntlTextChunk(raw string) (string, error) {

	b, e := hex.DecodeString(strings.TrimSpace(raw))
	if e != nil {
		return "", e
	}
	take := func() ([]byte, error) {
		p, r, ok := bytes.Cut(b, []byte{0})
		if !ok {
			return nil, fmt.Errorf("missing delimiter")
		}
		b = r
		return p, nil
	}
	key, e := take()
	if e != nil || len(key) < 1 || len(key) > 79 || len(b) < 2 {
		return "", fmt.Errorf("short header")
	}
	flag, method := b[0], b[1]
	b = b[2:]
	if flag > 1 || method != 0 {
		return "", fmt.Errorf("invalid compression header")
	}
	lang, e := take()
	if e != nil {
		return "", e
	}
	for _, v := range lang {
		if v > 127 {
			return "", fmt.Errorf("non ASCII language")
		}
	}
	title, e := take()
	if e != nil || !utf8.Valid(title) {
		return "", fmt.Errorf("bad translated name")
	}
	text := b
	if flag == 0 {
		z, e := zlib.NewReader(bytes.NewReader(b))
		if e != nil {
			return "", e
		}
		text, e = io.ReadAll(io.LimitReader(z, 65537))
		closeErr := z.Close()
		if e != nil {
			return "", e
		}
		if closeErr != nil {
			return "", closeErr
		}
	}
	if len(text) > 65536 || !utf8.Valid(text) {
		return "", fmt.Errorf("invalid or oversized text")
	}
	var kw []rune
	for _, c := range key {
		kw = append(kw, rune(c))
	}
	p, e := json.Marshal([]string{string(kw), string(lang), string(title), string(text)})
	return string(p), e
}
