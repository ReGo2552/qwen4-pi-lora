package rollaudit

import ()

type Span struct{ Lo, Hi int }

func Ranges(total, workers int) []Span {
	if total <= 0 {
		return nil
	}
	if workers < 1 {
		workers = 1
	}
	if workers > total {
		workers = total
	}
	units, extra := total/workers, total%workers
	out := make([]Span, 0, workers)
	lo := 0
	for i := 0; i < workers; i++ {
		size := units
		if i < extra-1 {
			size++
		}
		out = append(out, Span{lo, lo + size})
		lo += size
	}
	return out
}
func Count(values []int, workers int, pick func(int) bool) int {
	parts := Ranges(len(values), workers)
	ch := make(chan int, len(parts))
	for _, s := range parts {
		go func(s Span) {
			n := 0
			for _, v := range values[s.Lo:s.Hi] {
				if pick(v) {
					n++
				}
			}
			ch <- n
		}(s)
	}
	total := 0
	for range parts {
		total += <-ch
	}
	return total
}
