package main

import (
	"fmt"
	"io"
)

var convertProfileStates = func(input string) (string, error) {
	return "", fmt.Errorf("goroutine_header_counts: no converter registered")
}

func ProfileStates(input string) (string, error) { return convertProfileStates(input) }

var streamProfileStates = func(src io.Reader, dst io.Writer) error { return fmt.Errorf("converter not registered") }

func ConvertProfileStates(src io.Reader, dst io.Writer) error { return streamProfileStates(src, dst) }
