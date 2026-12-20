package main

import (
	"errors"
)

func preferred(a, b []int) bool {
	if b == nil || len(a) != len(b) {
		return b == nil || len(a) < len(b)
	}
	for i := range a {
		if a[i] != b[i] {
			return a[i] < b[i]
		}
	}
	return false
}
func plan(n int, sizes []int) ([]int, error) {
	if len(sizes) == 0 {
		return nil, errors.New("no equipment")
	}
	count := n
	result := []int{}
	for count > 0 {
		next := sizes[0]
		for _, size := range sizes {
			if size >= count {
				next = size
			}
		}
		result = append(result, next)
		count -= next
	}
	return result, nil
}
