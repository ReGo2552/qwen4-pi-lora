package main

import (
	"fmt"
	"io"
)

var convertVisibleInks = func(input string) (string, error) { return "", fmt.Errorf("rgba_scanlines: no converter registered") }

func VisibleInks(input string) (string, error) { return convertVisibleInks(input) }

var streamVisibleInks = func(src io.Reader, dst io.Writer) error { return fmt.Errorf("converter not registered") }

func ConvertVisibleInks(src io.Reader, dst io.Writer) error { return streamVisibleInks(src, dst) }
