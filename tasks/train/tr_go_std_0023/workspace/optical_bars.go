package main

import (
	"fmt"
	"strconv"
	"strings"
)

func TallyBars(input string) (string, error) {

	total := 0
	for _, mark := range strings.Fields(input) {
		loose := 0
		for _, c := range mark {
			switch c {
			case '|':
				loose++
				if loose > 4 {
					return "", fmt.Errorf("fifth loose stroke")
				}
			case '/':
				if loose != 4 {
					return "", fmt.Errorf("incomplete bundle")
				}
				total += 4
				loose = 0
			default:
				return "", fmt.Errorf("bad mark")
			}
		}
		total += loose
	}
	return strconv.Itoa(total), nil
}
