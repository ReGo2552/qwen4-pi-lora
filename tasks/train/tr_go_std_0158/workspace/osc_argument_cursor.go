package oscargumentcursor

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"unicode/utf8"
)

func OscArgumentCursor(raw string) (string, error) {

	b, e := hex.DecodeString(strings.TrimSpace(raw))
	if e != nil {
		return "", e
	}
	pos := 0
	str := func() (string, error) {
		j := bytes.IndexByte(b[pos:], 0)
		if j < 0 {
			return "", io.ErrUnexpectedEOF
		}
		start := pos
		end := pos + j
		pos = (end + 4) &^ 3
		if pos > len(b) {
			return "", io.ErrUnexpectedEOF
		}
		for _, x := range b[end:pos] {
			if x != 0 {
				return "", fmt.Errorf("nonzero string padding")
			}
		}
		if !utf8.Valid(b[start:end]) {
			return "", fmt.Errorf("invalid UTF-8")
		}
		return string(b[start:end]), nil
	}
	route, e := str()
	if e != nil || !strings.HasPrefix(route, "/") {
		return "", fmt.Errorf("invalid address")
	}
	types, e := str()
	if e != nil || !strings.HasPrefix(types, ",") {
		return "", fmt.Errorf("missing tags")
	}
	out := []any{route}
	for _, tag := range types[1:] {
		switch tag {
		case 'i':
			if len(b)-pos < 4 {
				return "", io.ErrUnexpectedEOF
			}
			out = append(out, binary.BigEndian.Uint32(b[pos:]))
			pos += 4
		case 's':
			value, e := str()
			if e != nil {
				return "", e
			}
			out = append(out, value)
		case 'T', 'F':
			out = append(out, tag == 'T')
		default:
			return "", fmt.Errorf("invalid OSC tag")
		}
	}
	if pos != len(b) {
		return "", fmt.Errorf("unexpected tail")
	}
	v, e := json.Marshal(out)
	return string(v), e

}
