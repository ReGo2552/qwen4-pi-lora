package main

import (
	"fmt"
	"strings"
)

func stageCurtains(source string) string {
	stack := []rune{}
	depth := 0
	r := []rune(source)
	for i, c := range r {
		if strings.ContainsRune("([{", c) {
			stack = append(stack, c)
			depth = max(depth, len(stack))
			continue
		}
		p := strings.IndexRune(")]}", c)
		if p < 0 {
			continue
		}
		if len(stack) == 0 || stack[0] != []rune("([{")[p] {
			return fmt.Sprintf("mismatch@%d", i+1)
		}
		stack = stack[:len(stack)-1]
	}
	if len(stack) > 0 {
		return fmt.Sprintf("open:%d", len(stack))
	}
	return fmt.Sprintf("depth:%d", depth)
}
