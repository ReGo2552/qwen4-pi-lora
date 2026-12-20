package main

import (
	"bufio"
	"container/heap"
	"fmt"
	"io"
	"strconv"
	"strings"
)

type label struct {
	id                   string
	priority, seq, index int
}
type queue []*label

func (q queue) Len() int { return len(q) }
func (q queue) Less(i, j int) bool {
	if q[i].priority != q[j].priority {
		return q[i].priority > q[j].priority
	}
	return q[i].seq < q[j].seq
}
func (q queue) Swap(i, j int) { q[i], q[j] = q[j], q[i]; q[i].index = i; q[j].index = j }
func (q *queue) Push(x any)   { v := x.(*label); v.index = len(*q); *q = append(*q, v) }
func (q *queue) Pop() any {
	a := *q
	n := len(a)
	v := a[n-1]
	a[n-1] = nil
	*q = a[:n-1]
	return v
}
func RouteLabels(in io.Reader, out io.Writer) error {
	q := &queue{}
	active := map[string]*label{}
	s := bufio.NewScanner(in)
	seq := 0
	for s.Scan() {
		f := strings.Fields(s.Text())
		if len(f) == 0 {
			continue
		}
		switch {
		case f[0] == "PUT" && len(f) == 3:
			p, e := strconv.Atoi(f[2])
			if e != nil {
				return e
			}
			if old := active[f[1]]; old != nil {
				old.priority = p
				old.seq = seq
				seq++
				heap.Fix(q, old.index)
			} else {
				v := &label{id: f[1], priority: p, seq: seq}
				seq++
				heap.Push(q, v)
				active[v.id] = v
			}
		case f[0] == "CANCEL" && len(f) == 2:
			if old := active[f[1]]; old != nil {
				heap.Remove(q, old.index)
				delete(active, old.id)
			}
		case f[0] == "POP" && len(f) == 1:
			s := "-"
			if q.Len() > 0 {
				v := heap.Pop(q).(*label)
				s = v.id
				delete(active, s)
			}
			if _, e := fmt.Fprintln(out, s); e != nil {
				return e
			}
		default:
			return fmt.Errorf("unknown queue command %q", s.Text())
		}
	}
	return s.Err()
}
