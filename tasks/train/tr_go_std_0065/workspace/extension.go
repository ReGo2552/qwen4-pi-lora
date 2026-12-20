package main

import (
	"fmt"
	"io"
)

var convertSwatchOver = func(input string) (string, error) { return "", fmt.Errorf("palette_over: no converter registered") }

func SwatchOver(input string) (string, error) { return convertSwatchOver(input) }

var streamSwatchOver = func(src io.Reader, dst io.Writer) error { return fmt.Errorf("converter not registered") }

func ConvertSwatchOver(src io.Reader, dst io.Writer) error { return streamSwatchOver(src, dst) }
