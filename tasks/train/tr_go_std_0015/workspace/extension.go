package main

import (
	"fmt"
)

var convertJobReceipt = func(input string) (string, error) { return "", fmt.Errorf("print_receipt: no converter registered") }

func JobReceipt(input string) (string, error) { return convertJobReceipt(input) }
