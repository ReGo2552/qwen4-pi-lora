package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
)

func countNotebook(r io.Reader) (int64, int64, error) {
	var total, lines int64
	var last byte
	var buf [8192]byte
	for {
		n, e := r.Read(buf[:])
		if n > 0 {
			total += int64(n)
			lines += int64(bytes.Count(buf[:n], []byte{'\n'}))
			last = buf[n-1]
		}
		if e == io.EOF {
			break
		}
		if e != nil {
			return 0, 0, e
		}
	}
	if total > 0 && last != '\n' {
		lines++
	}
	return total, lines, nil
}
func ListNotebooks(in io.Reader, out io.Writer) error {
	br := bufio.NewReader(in)
	for {
		if _, e := br.Peek(1); e == io.EOF {
			return nil
		} else if e != nil {
			return e
		}
		gz, e := gzip.NewReader(br)
		if e != nil {
			return e
		}
		gz.Multistream(true)
		label := gz.Name
		if label == "" {
			label = "-"
		}
		size, lines, e := countNotebook(gz)
		ce := gz.Close()
		if e != nil {
			return e
		}
		if ce != nil {
			return ce
		}
		if _, e = fmt.Fprintf(out, "%s\t%d\t%d\n", label, size, lines); e != nil {
			return e
		}
	}
}
