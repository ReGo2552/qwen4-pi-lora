package main

import (
	"bytes"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
)

func wireEndpointCards(raw string) ([]byte, error) { return []byte(raw), nil }
func ConvertEndpointCards(src io.Reader, dst io.Writer) error {

	b, e := io.ReadAll(src)
	if e != nil {
		return e
	}
	var rows []string
	for _, line := range strings.Split(string(b), "\n") {
		v := strings.TrimSpace(line)
		if v == "" {
			continue
		}
		host, port, e := net.SplitHostPort(strings.Trim(v, "[]"))
		if e != nil || host == "" {
			return fmt.Errorf("bad endpoint")
		}
		p, e := strconv.ParseUint(port, 10, 16)
		if e != nil || p == 0 {
			return fmt.Errorf("bad port")
		}
		rows = append(rows, fmt.Sprintf("%s | %d", host, p))
	}
	_, e = io.WriteString(dst, strings.Join(rows, "\n"))
	return e
}
func EndpointCards(input string) (string, error) {

	raw, err := wireEndpointCards(input)
	if err != nil {
		return "", err
	}
	var dst bytes.Buffer
	if err := ConvertEndpointCards(bytes.NewReader(raw), &dst); err != nil {
		return "", err
	}
	return dst.String(), nil
}
