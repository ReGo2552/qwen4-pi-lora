package icctagviews

import (
	"encoding/binary"
	"fmt"
)

func LoadTags(blob []byte) (map[string][]byte, error) {
	if len(blob) < 4 {
		return nil, fmt.Errorf("short header")
	}
	n := uint64(binary.BigEndian.Uint32(blob))
	start := 4 + n*12
	if n > 256 || start > uint64(len(blob)) {
		return nil, fmt.Errorf("broken table")
	}
	out := map[string][]byte{}
	for i := uint64(4); i < start; i += 12 {
		key := string(blob[i : i+4])
		if _, ok := out[key]; ok {
			return nil, fmt.Errorf("duplicate signature")
		}
		a := uint64(binary.BigEndian.Uint32(blob[i+4:]))
		size := uint64(binary.BigEndian.Uint32(blob[i+8:]))
		if a < start || a+size > uint64(len(blob)) {
			return nil, fmt.Errorf("incorrect view")
		}
		out[key] = blob[a : a+size]
	}
	return out, nil
}
