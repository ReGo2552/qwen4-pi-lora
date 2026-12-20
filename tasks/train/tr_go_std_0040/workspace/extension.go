package main

import (
	"fmt"
	"io"
)

var convertExportedMethods = func(input string) (string, error) { return "", fmt.Errorf("go_method_list: no converter registered") }

func ExportedMethods(input string) (string, error) { return convertExportedMethods(input) }

var streamExportedMethods = func(src io.Reader, dst io.Writer) error { return fmt.Errorf("converter not registered") }

func ConvertExportedMethods(src io.Reader, dst io.Writer) error {
	return streamExportedMethods(src, dst)
}
