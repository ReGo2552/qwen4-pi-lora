package main

import (
	"fmt"
)

var convertTailRows = func(input string) (string, error) { return "", fmt.Errorf("file_tail_rows: no converter registered") }

func TailRows(input string) (string, error) { return convertTailRows(input) }
