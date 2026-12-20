package main

func fourthPage(source string) string {
	r := []rune(source)
	last := map[rune]int{}
	left, at, best := 0, 0, 0
	for i, c := range r {
		if after, ok := last[c]; ok && after > left {
			left = after
		}
		last[c] = i + 1
		if n := i - left + 1; n >= best {
			at = left
			best = n
		}
	}
	return string(r[at : at+best])
}
