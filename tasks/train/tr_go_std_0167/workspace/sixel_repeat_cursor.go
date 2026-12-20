package sixelrepeatcursor

import (
	"fmt"
	"math"
	"strconv"
)

func SixelRepeatCursor(raw string) (string, error) {

	x, y, steps := 0, 0, 0
	lit := map[[2]int]bool{}
	for i := 0; i < len(raw); {
		op := raw[i]
		i++
		if op == '$' {
			x = 0
			continue
		}
		if op == '-' {
			y += 6
			continue
		}
		repeat := 1
		if op == '!' {
			start := i
			for i < len(raw) && raw[i] >= '0' && raw[i] <= '9' {
				i++
			}
			if start == i || i == len(raw) {
				return "", fmt.Errorf("missing repeat column")
			}
			n, e := strconv.Atoi(raw[start:i])
			if e != nil || n < 1 || n > 1024 {
				return "", fmt.Errorf("repeat out of range")
			}
			op = raw[i]
			i++
			repeat = n
		}
		if op < 63 || op > 126 || steps+repeat > 4096 {
			return "", fmt.Errorf("invalid column or expansion")
		}
		steps += repeat
		for k := 0; k < repeat; k++ {
			for b := 0; b < 6; b++ {
				if (op-63)&(1<<b) != 0 {
					lit[[2]int{x, b + y}] = true
				}
			}
			x++
		}
	}
	if len(lit) == 0 {
		return "empty", nil
	}
	x0, y0, x1, y1 := math.MaxInt, math.MaxInt, -1, -1
	for p := range lit {
		x0 = min(x0, p[0])
		y0 = min(y0, p[1])
		x1 = max(x1, p[0])
		y1 = max(y1, p[1])
	}
	return fmt.Sprintf("%d@%d,%d..%d,%d", len(lit), x0, y0, x1, y1), nil

}
