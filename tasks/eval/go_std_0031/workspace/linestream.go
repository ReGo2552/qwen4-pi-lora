package main

import (
	"bytes"
	"io"
)

func sendBytes(w io.Writer, b []byte) error {
	if len(b) == 0 {
		return nil
	}
	n, e := w.Write(b)
	if e != nil {
		return e
	}
	if n != len(b) {
		return io.ErrShortWrite
	}
	return nil
}
func NormalizeBreaks(in io.Reader, out io.Writer) error {
	var block [4096]byte
	pending := false
	for {
		n, e := in.Read(block[:])
		if e == io.EOF {
			n = 0
		}
		var cooked bytes.Buffer
		for _, c := range block[:n] {
			if pending {
				cooked.WriteByte('\n')
				pending = false
				if c == '\n' {
					continue
				}
			}
			if c == '\r' {
				pending = true
			} else {
				cooked.WriteByte(c)
			}
		}
		if e != nil && pending {
			cooked.WriteByte('\n')
			pending = false
		}
		if issue := sendBytes(out, cooked.Bytes()); issue != nil {
			return issue
		}
		if e == io.EOF {
			return nil
		}
		if e != nil {
			return e
		}
	}
}
