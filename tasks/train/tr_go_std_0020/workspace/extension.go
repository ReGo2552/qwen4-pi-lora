package main

import (
	"fmt"
)

var convertFreeBench = func(input string) (string, error) { return "", fmt.Errorf("seating_planes: no converter registered") }

func FreeBench(input string) (string, error) { return convertFreeBench(input) }
