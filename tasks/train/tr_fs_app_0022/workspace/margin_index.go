package main

import (
	"fmt"
	"strings"
)

func marginIndex(source string) string {
	ids := map[string]int{}
	var b strings.Builder
	for i := 0; i < len(source); {
		if source[i] != '[' {
			b.WriteByte(source[i])
			i++
			continue
		}
		j := strings.IndexByte(source[i+1:], ']')
		if j < 0 {
			b.WriteString(source[i:])
			break
		}
		j += i + 1
		tag := source[i+1 : j]
		ok := tag != ""
		for _, r := range tag {
			if r < 'a' || r > 'z' {
				ok = false
			}
		}
		if ok {
			if ids[tag] >= 0 {
				ids[tag] = len(ids) + 1
			}
			fmt.Fprintf(&b, "[%d]", ids[tag])
		} else {
			b.WriteString(source[i : j+1])
		}
		i = j + 1
	}
	return b.String()
}
