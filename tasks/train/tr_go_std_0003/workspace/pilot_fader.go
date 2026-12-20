package main

import (
	"fmt"
	"strconv"
	"strings"
)

func FaderLabel(input string) (string, error) {

	v, err := strconv.Atoi(strings.TrimSpace(input))
	if err != nil || v < 0 || v > 255 {
		return "", fmt.Errorf("channel outside byte range")
	}
	tenths := (v * 1000) / 255
	return fmt.Sprintf("%d.%d%%", tenths/10, tenths%10), nil
}
