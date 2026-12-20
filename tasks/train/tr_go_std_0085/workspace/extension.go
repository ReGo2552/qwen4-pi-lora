package main

import (
	"fmt"
	"io"
)

var convertARMembers = func(input string) (string, error) { return "", fmt.Errorf("ar_members: no converter registered") }

func ARMembers(input string) (string, error) { return convertARMembers(input) }

var streamARMembers = func(src io.Reader, dst io.Writer) error { return fmt.Errorf("converter not registered") }

func ConvertARMembers(src io.Reader, dst io.Writer) error { return streamARMembers(src, dst) }
