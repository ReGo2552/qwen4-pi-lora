package packedmetric

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"strings"
)

type chunk struct {
	num  uint64
	wire int
	data []byte
}
type document []chunk

func takeU(b []byte) (uint64, int, error) {
	v, n := binary.Uvarint(b)
	if n <= 0 {
		return 0, 0, fmt.Errorf("incomplete or oversized varint")
	}
	return v, n, nil
}
func decodePackedMetric(raw string) (document, error) {

	b, e := hex.DecodeString(strings.TrimSpace(raw))
	if e != nil {
		return nil, e
	}
	var out document
	for len(b) > 0 {
		k, n, e := takeU(b)
		if e != nil || k>>3 == 0 {
			return nil, fmt.Errorf("bad field tag")
		}
		b = b[n:]
		c := chunk{num: k >> 3, wire: int(k & 7)}
		size := 0
		switch c.wire {
		case 0:
			_, n, e := takeU(b)
			if e != nil {
				return nil, e
			}
			size = n
		case 1:
			size = 8
		case 5:
			size = 4
		case 2:
			v, n, e := takeU(b)
			if e != nil || v > uint64(len(b)-n) {
				return nil, fmt.Errorf("bad packed length")
			}
			b = b[n:]
			size = int(v)
		default:
			return nil, fmt.Errorf("unsupported wire")
		}
		if len(b) < size {
			return nil, fmt.Errorf("truncated field")
		}
		c.data = b[:size]
		b = b[size:]
		if c.wire == 2 && size == 0 {
			return nil, fmt.Errorf("empty segment")
		}
		out = append(out, c)
	}
	return out, nil
}
