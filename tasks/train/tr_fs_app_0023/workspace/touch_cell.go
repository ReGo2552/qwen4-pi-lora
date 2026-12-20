package main

import (
	"fmt"
)

func touchCell(source string) string {
	var rows [3][2]byte
	for i := range rows {
		rows[i] = [2]byte{'.', '.'}
	}
	for _, c := range source {
		if c >= '1' && c <= '6' {
			n := int(c - '1')
			rows[n/2][n%2] = '#'
		}
	}
	return fmt.Sprintf("%s\n%s\n%s", rows[0][:], rows[1][:], rows[2][:])
}
