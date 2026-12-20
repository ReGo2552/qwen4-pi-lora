package pcmenvelope

import (
	"fmt"
	"io"
)

func Envelope(r io.Reader, k int) ([]int32, error) {
	if k < 1 || k > 1024 {
		return nil, fmt.Errorf("bad window")
	}
	var buf [3]byte
	var result []int32
	var peak int32
	in := 0
	for {
		_, e := io.ReadFull(r, buf[:])
		if e == io.EOF {
			break
		}
		if e != nil {
			return nil, e
		}
		n := int32(buf[0]) | int32(buf[1])<<8 | int32(buf[2])<<16
		if n > 0x800000 {
			n -= 1 << 23
		}
		if n < 0 {
			n = -n
		}
		peak = max(peak, n)
		in++
		if in == k {
			result = append(result, peak)
			in = 0
			peak = 0
		}
	}
	if in > 0 {
		result = append(result, peak)
	}
	return result, nil
}
