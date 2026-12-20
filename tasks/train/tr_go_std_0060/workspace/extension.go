package main

import (
	"fmt"
	"io"
)

var convertSpelledPath = func(input string) (string, error) { return "", fmt.Errorf("route_spelling: no converter registered") }

func SpelledPath(input string) (string, error) { return convertSpelledPath(input) }

var streamSpelledPath = func(src io.Reader, dst io.Writer) error { return fmt.Errorf("converter not registered") }

func ConvertSpelledPath(src io.Reader, dst io.Writer) error { return streamSpelledPath(src, dst) }
