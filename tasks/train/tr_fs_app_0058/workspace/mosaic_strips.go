package main

import (
	"strconv"
	"strings"
)

func mosaicStrips(source string) string {
	s := strings.TrimSpace(source)
	if len(s) > 35 || strings.Trim(s, ".#") != "" {
		return "invalid"
	}
	d := make([]int, len(s)+1)
	d[0] = 1
	for i := 1; i <= len(s); i++ {
		d[i] = d[i-1]
		if i >= 2 && s[i-1] == '.' {
			d[i] += d[i-2]
		}
	}
	return strconv.Itoa(d[len(s)])
}
