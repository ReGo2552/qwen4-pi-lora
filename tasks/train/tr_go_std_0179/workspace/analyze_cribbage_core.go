package cribbagecore

import (
	"fmt"
)

func materializeCribbageCore(doc document) (string, error) {

	fif, pairs, maxrun, runs := 0, 0, 0, 0
	for mask := 1; mask < 1<<len(doc); mask++ {
		sum, lo, hi, size := 0, 14, 0, 0
		var seen [14]bool
		dup := false
		for j, v := range doc {
			if mask&(1<<j) == 0 {
				continue
			}
			sum += min(v, 10)
			size++
			if seen[v] {
				dup = true
			}
			seen[v] = true
			lo = min(lo, v)
			hi = max(hi, v)
		}
		if sum == 15 {
			fif += 2
		}
		if size == 2 && dup {
			pairs += 2
		}
		if !dup && size >= 3 && hi-lo+1 == size {
			if size > maxrun {
				maxrun = size
				runs = 0
			}
			if size == maxrun {
				runs = size
			}
		}
	}
	return fmt.Sprintf("fifteens=%d pairs=%d runs=%d", fif, pairs, runs), nil
}

// CribbageCore reports the outcome for a complete input; failed parses never return partial data.
func CribbageCore(raw string) (string, error) {
	doc, err := decodeCribbageCore(raw)
	if err != nil {
		return "", err
	}
	return materializeCribbageCore(doc)
}
