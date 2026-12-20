package main

import (
	"fmt"
	"strconv"
	"strings"
)

func TilePosition(input string) (string, error) {

	f := strings.Fields(input)
	if len(f) != 3 {
		return "", fmt.Errorf("need width height index")
	}
	a := [3]int{}
	for i, s := range f {
		v, e := strconv.Atoi(s)
		if e != nil {
			return "", e
		}
		a[i] = v
	}
	w, h, id := a[0], a[1], a[2]
	if w < 1 || w > 1000 || h < 1 || h > 1000 || id < 1 || id > w*h {
		return "", fmt.Errorf("outside board")
	}
	row := (id - 1) / w
	col := (id - 1) % w
	if row%2 == 0 {
		col = w - 1 - col
	}
	return fmt.Sprintf("%d,%d", col, row), nil
}
