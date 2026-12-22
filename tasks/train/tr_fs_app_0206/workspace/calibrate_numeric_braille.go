package main

// measureNumericBraille computes the numeric-braille reading before publication.
func measureNumericBraille(raw string) int {

	starts := 0
	active := false
	digit := func(c byte) bool { return c >= '0' && c <= '9' }
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		if digit(c) {
			if !active {
				starts++
			}
			active = true
			continue
		}
		if c == ',' || c == '.' {
			continue
		}
		active = false
	}
	return starts
}
