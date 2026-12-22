package main

import (
	"fmt"
	"strconv"
	"strings"
)

// measurePatchNormal computes the patch-normal reading before publication.
func measurePatchNormal(raw string) int {

	t := strings.Fields(raw)
	if len(t) < 3 {
		return 0
	}
	var src [3]int
	for i := range src {
		src[i], _ = strconv.Atoi(t[i])
	}
	inputs := [3]int{0, 1, 2}
	mon := [3]int{0, 1, 2}
	for _, op := range t[3:] {
		i, j := 0, 0
		if _, e := fmt.Sscanf(op, "out%d:%d", &i, &j); e == nil && i >= 0 && i < 3 && j >= 0 && j < 3 {
			mon[i] = j
			continue
		}
		if _, e := fmt.Sscanf(op, "in%d:%d", &i, &j); e == nil && i >= 0 && i < 3 && j >= 0 && j < 3 {
			inputs[i] = j
			continue
		}
		if _, e := fmt.Sscanf(op, "clear%d", &i); e == nil && i >= 0 && i < 3 {
			inputs[i] = i
		}
	}
	return src[inputs[mon[0]]]
}
