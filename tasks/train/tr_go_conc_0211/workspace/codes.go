package registerfork

import (
	"context"
	"errors"
)

type State struct{ X, Y, Z int }

func sCode(s State) int  { return s.X + 4*s.Y + 16*s.Z }
func decode(v int) State { return State{v % 4, (v / 4) % 4, v / 16} }
func selectInt(b bool, x, y int) int {
	if b {
		return x
	}
	return y
}

type Edges [64][4]int
type Query struct{ Start, Alternate, Target, Limit, Dial int }
type Answer struct {
	Depth  int
	Values []int
}
type Probe func(context.Context, int) error

var ErrQuery = errors.New("state query outside the model")

func (q Query) valid() bool {
	if q.Limit < 0 || q.Limit > 12 || q.Dial < 0 || q.Dial > 3 {
		return false
	}
	for _, v := range []int{q.Start, q.Alternate, q.Target} {
		if v < 0 || v >= 64 {
			return false
		}
	}
	return true
}
func links(g Edges, disabled int) (out [64][]int) {
	for from, row := range g {
		for op, to := range row {
			if op != disabled && to >= 0 {
				out[from] = append(out[from], to)
			}
		}
	}
	return
}
func reverse(m [64][]int) (out [64][]int) {
	for a, row := range m {
		for _, b := range row {
			out[b] = append(out[b], a)
		}
	}
	return
}
func distances(ctx context.Context, start int, arcs [64][]int, limit int) ([64]int, error) {
	var d [64]int
	for i := range d {
		d[i] = -1
	}
	d[start] = 0
	queue := []int{start}
	for head := 0; head < len(queue); head++ {
		if e := ctx.Err(); e != nil {
			return d, e
		}
		at := queue[head]
		if d[at] >= limit {
			continue
		}
		for _, v := range arcs[at] {
			if d[v] < 0 {
				d[v] = d[at] + 1
				queue = append(queue, v)
			}
		}
	}
	return d, nil
}
func contains(xs []int, k int) bool {
	for _, x := range xs {
		if x == k {
			return true
		}
	}
	return false
}
func keys(set map[int]bool) []int {
	var out []int
	for v := 0; v < 64; v++ {
		if set[v] {
			out = append(out, v)
		}
	}
	return out
}
