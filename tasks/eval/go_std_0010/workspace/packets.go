package main

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
)

const MaxFrame = 4096

func DecodeFrames(in io.Reader, out io.Writer) error {
	var size [2]byte
	for {
		n, e := io.ReadFull(in, size[:])
		if e == io.EOF && n == 0 {
			return nil
		}
		if e != nil {
			return e
		}
		length := int(binary.BigEndian.Uint16(size[:]))
		if length > MaxFrame {
			return fmt.Errorf("frame length %d exceeds limit", length)
		}
		frame := make([]byte, length)
		if len(frame) > 0 {
			n, e := in.Read(frame)
			if e != nil {
				return e
			}
			if n != len(frame) {
				return fmt.Errorf("short buffer")
			}
		}
		if _, e := fmt.Fprintln(out, hex.EncodeToString(frame)); e != nil {
			return e
		}
	}
}
