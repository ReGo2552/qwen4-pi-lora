package decodeddrainreader

import (
	"fmt"
	"io"
)

func ReadSuffix(src io.Reader, n int) ([]byte, error) {
	if n < 0 || n > 65536 {
		return nil, fmt.Errorf("suffix bounds")
	}
	buf := make([]byte, n)
	tmp := make([]byte, 1024)
	pos, count := 0, 0
	for {
		got, e := src.Read(tmp)
		if e == io.EOF {
			break
		}
		for _, b := range tmp[:got] {
			if n != 0 {
				buf[pos] = b
				pos = (pos + 1) % n
				count = min(n, count+1)
			}
		}
		if e == io.EOF {
			break
		}
		if e != nil {
			return nil, e
		}
	}
	if count < n {
		return append([]byte(nil), buf[:count]...), nil
	}
	out := make([]byte, 0, count)
	out = append(out, buf[pos:]...)
	out = append(out, buf[:pos]...)
	return out, nil
}
