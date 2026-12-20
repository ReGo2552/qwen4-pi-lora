package main

import (
	"fmt"
	"strconv"
	"strings"
)

func BrightSample(input string) (string, error) {

	var fields []string
	for _, line := range strings.Split(input, "\n") {
		s, _, _ := strings.Cut(line, "#")
		fields = append(fields, strings.Fields(s)...)
	}
	if len(fields) < 4 || fields[0] != "P3" {
		return "", fmt.Errorf("missing P3 header")
	}
	nums := make([]int, 0, len(fields)-1)
	for _, t := range fields[1:] {
		v, e := strconv.Atoi(t)
		if e != nil {
			return "", e
		}
		nums = append(nums, v)
	}
	w, h, max := nums[0], nums[1], nums[2]
	if w < 1 || w > 64 || h < 1 || h > 64 || max < 1 || max > 65535 || len(nums) != 3+3*w*h {
		return "", fmt.Errorf("invalid raster")
	}
	best, score := 0, -1
	for i := 0; i < w*h; i++ {
		s := 0
		for _, v := range nums[3+3*i : 6+3*i] {
			if v < 0 || v > max {
				return "", fmt.Errorf("sample out of range")
			}
			s += v
		}
		if s >= score {
			best, score = i, s
		}
	}
	return fmt.Sprintf("%d,%d", best%w, best/w), nil
}
