package tarnumericfield

import (
	"encoding/hex"
	"fmt"
	"math/big"
	"strings"
)

// TarNumericField is the entry point used by the local smoke tests.
func TarNumericField(raw string) (string, error) {

	b, e := hex.DecodeString(strings.TrimSpace(raw))
	if e != nil || len(b) == 0 || len(b) > 12 {
		return "", fmt.Errorf("bad field length")
	}
	if b[0]&128 == 0 {
		s := strings.Trim(string(b), " \x00")
		if s == "" {
			return "", fmt.Errorf("empty octal")
		}
		for _, r := range s {
			if r < '0' || r > '7' {
				return "", fmt.Errorf("invalid octal")
			}
		}
		v, _ := new(big.Int).SetString(s, 8)
		return v.String(), nil
	}
	neg := b[0]&64 != 0
	b[0] &= 127
	v := new(big.Int).SetBytes(b)
	if neg {
		m := new(big.Int).Lsh(big.NewInt(1), uint(8*len(b)))
		v.Sub(v, m)
	}
	return v.String(), nil
}
