package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
)

// Callers may pass one input on stdin or any number of literal records after --args.
// Multi-record output is buffered until every record is valid.
func runSeparatedSizes(args []string, src io.Reader, dst io.Writer) error {
	if len(args) == 0 {
		b, err := io.ReadAll(src)
		if err != nil {
			return err
		}
		v, err := SeparatedSizes(string(b))
		if err != nil {
			return err
		}
		_, err = io.WriteString(dst, v)
		return err
	}
	if args[0] != "--args" {
		return fmt.Errorf("usage: record_separator [--args RECORD ...]")
	}
	var report bytes.Buffer
	for i, v := range args[1:] {
		answer, err := SeparatedSizes(v)
		if err != nil {
			return fmt.Errorf("argument %d: %w", i+1, err)
		}
		if i > 0 {
			report.WriteByte('\n')
		}
		report.WriteString(answer)
	}
	_, err := io.Copy(dst, &report)
	return err
}
func main() {
	if err := runSeparatedSizes(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
