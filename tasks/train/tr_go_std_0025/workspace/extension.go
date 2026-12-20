package main

import (
	"fmt"
)

var convertKeyDuration = func(input string) (string, error) { return "", fmt.Errorf("mora_meter: no converter registered") }

func KeyDuration(input string) (string, error) { return convertKeyDuration(input) }
