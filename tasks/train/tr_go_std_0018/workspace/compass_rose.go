package main

import (
	"fmt"
	"strconv"
	"strings"
)

func RosePoint(input string) (string, error) {

	v, e := strconv.Atoi(strings.TrimSpace(input))
	if e != nil || v < -100000 || v > 100000 {
		return "", fmt.Errorf("angle outside dial")
	}
	dirs := [...]string{"N", "NE", "E", "SE", "S", "SW", "W", "NW"}
	d := (v%360 + 360) % 360
	return dirs[(d/45)%8], nil
}
