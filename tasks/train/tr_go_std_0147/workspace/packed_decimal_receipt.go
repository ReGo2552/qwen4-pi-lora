package packeddecimalreceipt

import (
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
)

func PackedDecimalReceipt(raw string) (string, error) {

	h, text, ok := strings.Cut(raw, "\n")
	if !ok {
		return "", fmt.Errorf("scale header")
	}
	scale, e := strconv.Atoi(h)
	if e != nil || scale < 0 || scale > 32 {
		return "", fmt.Errorf("scale range")
	}
	b, e := hex.DecodeString(strings.TrimSpace(text))
	if e != nil || len(b) == 0 {
		return "", fmt.Errorf("invalid packed bytes")
	}
	sign := b[len(b)-1] & 15
	if sign != 12 && sign != 13 && sign != 15 {
		return "", fmt.Errorf("bad sign nibble")
	}
	var digits strings.Builder
	for i, x := range b {
		parts := []byte{x >> 4, x & 15}
		if i == len(b)-1 {
			parts = parts[:1]
		}
		for _, n := range parts {
			if n > 9 {
				return "", fmt.Errorf("bad packed digit")
			}
			digits.WriteByte('0' + n)
		}
	}
	s := strings.TrimLeft(digits.String(), "0")
	negative := sign == 13
	for len(s) <= scale {
		s = "0" + s
	}
	if scale > 0 {
		j := len(s) - scale
		s = s[:j] + "." + s[j:]
	}
	if negative {
		s = "-" + s
	}
	return s, nil

}
