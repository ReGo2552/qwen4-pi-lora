package main

import (
	"fmt"
)

func CountStitches(input string) (string, error) {

	k, p, count := 0, 0, 0
	pending := false
	for _, r := range input {
		if r >= '0' && r <= '9' {
			if !pending && r == '0' {
				return "", fmt.Errorf("leading zero")
			}
			pending = true
			count = count*10 + int(r-'0')
			if count > 100 {
				return "", fmt.Errorf("repeat too large")
			}
			continue
		}
		if r != 'K' && r != 'P' {
			return "", fmt.Errorf("invalid stitch")
		}
		if !pending {
			count = 1
		}
		if r == 'K' {
			k += count
		} else {
			p += count
		}
		count = 0
		pending = true
	}
	if pending {
		return "", fmt.Errorf("missing stitch")
	}
	return fmt.Sprintf("%d:%d", k, p), nil
}
