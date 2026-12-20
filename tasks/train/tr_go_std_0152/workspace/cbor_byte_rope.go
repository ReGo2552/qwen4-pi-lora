package cborbyterope

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"strings"
)

func CborByteRope(raw string) (string, error) {

	data, e := hex.DecodeString(strings.TrimSpace(raw))
	if e != nil {
		return "", e
	}
	pos := 0
	part := func() (length int, indef bool, err error) {
		if pos >= len(data) {
			return 0, false, io.ErrUnexpectedEOF
		}
		tag := data[pos]
		pos++
		if tag>>5 != 2 {
			return 0, false, fmt.Errorf("not bytes")
		}
		a := tag & 31
		switch {
		case a < 24:
			return int(a), false, nil
		case a == 24:
			if pos == len(data) {
				return 0, false, io.ErrUnexpectedEOF
			}
			n := int(data[pos])
			pos++
			return n, false, nil
		case a == 25:
			if pos+2 > len(data) {
				return 0, false, io.ErrUnexpectedEOF
			}
			n := int(binary.BigEndian.Uint16(data[pos:]))
			pos += 2
			return n, false, nil
		case a == 31:
			return 0, true, nil
		}
		return 0, false, fmt.Errorf("unsupported length")
	}
	n, open, e := part()
	if e != nil {
		return "", e
	}
	var out []byte
	for {
		if open {
			if pos >= len(data) {
				return "", fmt.Errorf("missing break")
			}
			if data[pos] == 255 {
				pos++
				break
			}
			var nest bool
			n, nest, e = part()
			if e != nil || nest {
				return "", fmt.Errorf("invalid chunk")
			}
		}
		if n > len(data)-pos {
			return "", io.ErrUnexpectedEOF
		}
		out = append(out, data[pos:pos+n]...)
		pos += n
		if !open {
			break
		}
	}
	if pos > len(data) {
		return "", fmt.Errorf("trailing bytes")
	}
	return hex.EncodeToString(out), nil

}
