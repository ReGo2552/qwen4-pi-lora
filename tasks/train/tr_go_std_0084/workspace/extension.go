package main

import (
	"fmt"
	"io"
)

var convertCoveredStatements = func(input string) (string, error) { return "", fmt.Errorf("coverage_weight: no converter registered") }

func CoveredStatements(input string) (string, error) { return convertCoveredStatements(input) }

var streamCoveredStatements = func(src io.Reader, dst io.Writer) error { return fmt.Errorf("converter not registered") }

func ConvertCoveredStatements(src io.Reader, dst io.Writer) error {
	return streamCoveredStatements(src, dst)
}
