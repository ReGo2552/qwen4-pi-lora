package main

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"strconv"
)

func wireFiniteMin(raw string) ([]byte, error) { return base64.StdEncoding.DecodeString(raw) }
func ConvertFiniteMin(src io.Reader, dst io.Writer) error {

	var n int
	var min float32
	var buf [4]byte
	for {
		_, e := io.ReadFull(src, buf[:])
		if e == io.EOF {
			break
		}
		if e != nil {
			return e
		}
		v := math.Float32frombits(binary.LittleEndian.Uint32(buf[:]))
		if math.IsNaN(float64(v)) {
			continue
		}
		if math.IsInf(float64(v), 0) {
			return fmt.Errorf("infinite sample")
		}
		if v < min {
			min = v
		}
		n++
	}
	result := "0:-"
	if n != 0 {
		result = fmt.Sprintf("%d:%s", n, strconv.FormatFloat(float64(min), 'g', -1, 32))
	}
	_, e := io.WriteString(dst, result)
	return e
}
func FiniteMin(input string) (string, error) {

	raw, err := wireFiniteMin(input)
	if err != nil {
		return "", err
	}
	var dst bytes.Buffer
	if err := ConvertFiniteMin(bytes.NewReader(raw), &dst); err != nil {
		return "", err
	}
	return dst.String(), nil
}
