package lspbodyframer

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

func NextMessage(r *bufio.Reader) ([]byte, error) {
	length := -1
	for {
		line, e := r.ReadString('\n')
		if e != nil {
			return nil, e
		}
		if !strings.HasSuffix(line, "\r\n") {
			return nil, fmt.Errorf("CRLF expected")
		}
		line = strings.TrimSuffix(line, "\r\n")
		if line == "" {
			break
		}
		k, v, ok := strings.Cut(line, ":")
		if !ok || k == "" {
			return nil, fmt.Errorf("header syntax")
		}
		if strings.EqualFold(k, "Content-Length") {
			s := strings.TrimSpace(v)
			if length > 0 || s == "" || strings.Trim(s, "0123456789") != "" {
				return nil, fmt.Errorf("bad Content-Length")
			}
			n, e := strconv.Atoi(s)
			if e != nil || n > 65536 {
				return nil, fmt.Errorf("size out of range")
			}
			length = n
		}
	}
	if length < 0 {
		return nil, fmt.Errorf("no length")
	}
	b := make([]byte, length)
	if _, e := io.ReadFull(r, b); e != nil {
		return nil, e
	}
	return b, nil
}
