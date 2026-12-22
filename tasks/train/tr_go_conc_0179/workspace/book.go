package cardaperture

import (
	"errors"
	"fmt"
	"math/bits"
)

type Link struct{ Left, Right, K, N int }
type Book struct {
	Options []uint16
	Links   []Link
}

var ErrBook = errors.New("bad domain workbook")
var ErrProgress = errors.New("domain solver failed to settle")

func (b Book) Validate() error {
	if len(b.Options) > 256 || len(b.Links) > 2048 {
		return fmt.Errorf("%w: oversized workbook", ErrBook)
	}
	for id, e := range b.Links {
		if e.Left < 0 || e.Right < 0 || e.Left >= len(b.Options) || e.Right >= len(b.Options) {
			return fmt.Errorf("%w: missing handle in link %d", ErrBook, id)
		}
		if e.K < 0 || e.K > 15 || e.N < 0 || e.N > 15 {
			return fmt.Errorf("%w: mark outside palette in link %d", ErrBook, id)
		}
	}
	return nil
}
func pop(x int) int { return bits.OnesCount16(uint16(x)) }
func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

type pair struct{ left, right uint16 }

func narrow(e Link, left, right uint16) pair {
	var ok pair
	for x := 0; x < 16; x++ {
		if left&(1<<x) == 0 {
			continue
		}
		for y := 0; y < 16; y++ {
			if e.Left == e.Right && x != y {
				continue
			}
			if right&(1<<y) == 0 || !match(x, y, e.K, e.N) {
				continue
			}
			ok.left |= 1 << x
			ok.right |= 1 << y
		}
	}
	return ok
}
