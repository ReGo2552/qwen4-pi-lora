package main

import (
	"fmt"
	"math/big"
	"strconv"
	"strings"
)

func QuiltRow(input string) (string, error) {

	n, e := strconv.Atoi(strings.TrimSpace(input))
	if e != nil || n < 0 || n > 120 {
		return "", fmt.Errorf("row out of range")
	}
	x := big.NewInt(1)
	out := make([]string, n+1)
	for k := 0; k <= n; k++ {
		out[k] = x.String()
		if k < n {
			x.Mul(x, big.NewInt(int64(n-k+1)))
			x.Quo(x, big.NewInt(int64(k+1)))
		}
	}
	return strings.Join(out, " "), nil
}
