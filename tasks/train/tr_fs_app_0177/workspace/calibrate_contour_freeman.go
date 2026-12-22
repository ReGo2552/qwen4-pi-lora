package main

// measureContourFreeman computes the contour-freeman reading before publication.
func measureContourFreeman(raw string) int {

	dirs := []int{}
	for _, c := range raw {
		if c >= '0' && c <= '7' {
			dirs = append(dirs, int(c-'0'))
		}
	}
	if len(dirs) < 2 {
		return 0
	}
	pen := 0
	for i, d := range dirs {
		q := dirs[(i+1)%len(dirs)]
		v := abs(d - q)
		pen += v
	}
	return pen
}
func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
