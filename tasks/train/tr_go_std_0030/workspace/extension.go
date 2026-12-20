package main

import (
	"fmt"
)

var convertRouteOptions = func(input string) (string, error) { return "", fmt.Errorf("sample_options: no converter registered") }

func RouteOptions(input string) (string, error) { return convertRouteOptions(input) }
