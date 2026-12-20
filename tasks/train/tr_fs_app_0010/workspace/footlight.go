package main

import (
	"fmt"
	"strconv"
	"strings"
)

func footlight(source string) string {
	found := []string{}
	for _, w := range strings.Fields(source) {
		p := strings.Split(w, ",")
		if len(p) != 2 {
			continue
		}
		x, e := strconv.Atoi(p[0])
		y, f := strconv.Atoi(p[1])
		if e != nil || f != nil {
			continue
		}
		if y >= 0 && y <= 5 && x > -y && x < y {
			found = append(found, fmt.Sprintf("%d:%d", x, y))
		}
	}
	return strings.Join(found, " ")
}
