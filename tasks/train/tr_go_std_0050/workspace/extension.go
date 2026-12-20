package main

import (
	"fmt"
)

var convertCabinetHelp = func(input string) (string, error) { return "", fmt.Errorf("cabinet_index: no converter registered") }

func CabinetHelp(input string) (string, error) { return convertCabinetHelp(input) }
