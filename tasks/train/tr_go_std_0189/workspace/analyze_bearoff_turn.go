package bearoffturn

import (
	"fmt"
	"slices"
)

func materializeBearoffTurn(doc document) (string, error) {

	bestN, bestSum := 0, 0
	var visit func([]int, []int, int, int)
	visit = func(board, remain []int, used, total int) {
		if used > bestN || (used == bestN && total < bestSum) {
			bestN, bestSum = used, total
		}
		if len(remain) == 0 {
			return
		}
		far := -1
		for j, x := range board {
			if x > 0 {
				far = j
			}
		}
		die := remain[0]
		for j, v := range board {
			if v == 0 || (die > j+1 && j != far) {
				continue
			}
			next := slices.Clone(board)
			next[j]--
			if j+1 > die {
				next[j-die]++
			}
			visit(next, remain[1:], used+1, total+die)
		}
	}
	for _, order := range doc.orders {
		visit(doc.Points, order, 0, 0)
	}
	return fmt.Sprintf("%d:%d", bestN, bestSum), nil
}

// BearoffTurn reports the outcome for a complete input; failed parses never return partial data.
func BearoffTurn(raw string) (string, error) {
	doc, err := decodeBearoffTurn(raw)
	if err != nil {
		return "", err
	}
	return materializeBearoffTurn(doc)
}
