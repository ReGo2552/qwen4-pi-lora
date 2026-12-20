package isobmfftopboxes

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"strings"
)

func IsobmffTopboxes(raw string) (string, error) {

	b, e := hex.DecodeString(strings.TrimSpace(raw))
	if e != nil {
		return "", e
	}
	var out []string
	for at := 0; at < len(b); {
		remain := b[at:]
		if len(remain) < 8 {
			return "", io.ErrUnexpectedEOF
		}
		n := uint64(binary.BigEndian.Uint32(remain))
		kind := string(remain[4:8])
		for _, v := range remain[4:8] {
			if v < 32 || v > 126 {
				return "", fmt.Errorf("box type")
			}
		}
		header := 8
		if n == 1 {
			if len(remain) < 16 {
				return "", io.ErrUnexpectedEOF
			}
			n = binary.BigEndian.Uint64(remain[8:])
			header = 16
		} else if n == 0 {
			n = uint64(len(remain))
		}
		if n < uint64(header) || n > uint64(len(remain)) {
			return "", fmt.Errorf("box size")
		}
		out = append(out, fmt.Sprintf("%s@%d+%d", kind, at+8, int(n)-header))
		at += int(n)
	}
	return strings.Join(out, " "), nil

}
