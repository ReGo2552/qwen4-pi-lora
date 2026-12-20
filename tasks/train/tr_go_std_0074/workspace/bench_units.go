package main

import (
	"bytes"
	"fmt"
	"io"
	"strconv"
	"strings"
)

func wireBenchColumns(raw string) ([]byte, error) { return []byte(raw), nil }
func ConvertBenchColumns(src io.Reader, dst io.Writer) error {

	buf, e := io.ReadAll(src)
	if e != nil {
		return e
	}
	var lines []string
	for _, raw := range strings.Split(string(buf), "\n") {
		f := strings.Fields(raw)
		if len(f) == 0 || !strings.HasPrefix(f[0], "Benchmark") {
			continue
		}
		if len(f) < 2 || (len(f)-2)%2 != 0 {
			return fmt.Errorf("incomplete metrics")
		}
		if _, e := strconv.ParseUint(f[1], 10, 64); e != nil {
			return e
		}
		for i := 2; i < len(f); i += 2 {
			if _, e := strconv.ParseFloat(f[i], 64); e != nil {
				return e
			}
			if i == 2 && f[i+1] == "ns/op" {
				lines = append(lines, f[0]+"="+f[i])
			}
		}
	}
	_, e = io.WriteString(dst, strings.Join(lines, "\n"))
	return e
}
func BenchColumns(input string) (string, error) {

	raw, err := wireBenchColumns(input)
	if err != nil {
		return "", err
	}
	var dst bytes.Buffer
	if err := ConvertBenchColumns(bytes.NewReader(raw), &dst); err != nil {
		return "", err
	}
	return dst.String(), nil
}
