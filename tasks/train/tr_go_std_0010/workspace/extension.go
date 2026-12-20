package main

import (
	"fmt"
)

var convertReelMarks = func(input string) (string, error) { return "", fmt.Errorf("reel_leader: no converter registered") }

func ReelMarks(input string) (string, error) { return convertReelMarks(input) }
