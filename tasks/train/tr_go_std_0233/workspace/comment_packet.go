package commentpacket

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"strings"
	"unicode/utf8"
)

// CommentPacket is the entry point used by the local smoke tests.
func CommentPacket(raw string) (string, error) {

	key, s, ok := strings.Cut(raw, "\n")
	if !ok || key == "" {
		return "", fmt.Errorf("key and block required")
	}
	b, e := hex.DecodeString(strings.TrimSpace(s))
	if e != nil {
		return "", e
	}
	u32 := func() (uint32, error) {
		if len(b) < 4 {
			return 0, io.ErrUnexpectedEOF
		}
		n := binary.LittleEndian.Uint32(b)
		b = b[4:]
		return n, nil
	}
	field := func() (string, error) {
		n, e := u32()
		if e != nil || uint64(n) > uint64(len(b)) {
			return "", io.ErrUnexpectedEOF
		}
		v := b[:n]
		b = b[n:]
		if !utf8.Valid(v) {
			return "", fmt.Errorf("bad UTF-8")
		}
		return string(v), nil
	}
	if _, e = field(); e != nil {
		return "", e
	}
	n, e := u32()
	if e != nil {
		return "", e
	}
	var out []string
	for ; n > 0; n-- {
		v, e := field()
		if e != nil {
			return "", e
		}
		k, val, ok := strings.Cut(v, "=")
		if !ok || k == "" {
			return "", fmt.Errorf("invalid comment")
		}
		if k == key {
			out = append(out, val)
		}
	}
	if len(b) > 0 {
		return "", fmt.Errorf("trailing bytes")
	}
	return strings.Join(out, "\n"), nil
}
