package cuejoin

import (
	"context"
	"reflect"
)

func Merge(ctx context.Context, inputs ...<-chan Cue) <-chan Item {
	out := make(chan Item)
	go func() {
		defer close(out)
		n := len(inputs)
		tr := tray{floor: make([]int, n), closed: make([]bool, n)}
		cases := []reflect.SelectCase{{Dir: reflect.SelectRecv, Chan: reflect.ValueOf(ctx.Done())}}
		for i, ch := range inputs {
			tr.floor[i] = -1
			cases = append(cases, reflect.SelectCase{Dir: reflect.SelectRecv, Chan: reflect.ValueOf(ch)})
		}
		for {
			if ctx.Err() != nil {
				return
			}
			for {
				row, ok := tr.take()
				if !ok {
					break
				}
				select {
				case out <- row:
				case <-ctx.Done():
					return
				}
			}
			if n == 0 {
				return
			}
			pos, v, ok := reflect.Select(cases)
			if pos == 0 {
				return
			}
			s := pos - 1
			if !ok {
				tr.floor[s] = 0
				cases[pos].Chan = reflect.Value{}
				n--
				continue
			}
			m := v.Interface().(Cue)
			if m.Watermark {
				tr.floor[s] = m.Tick
			} else {
				tr.pending = append(tr.pending, Item{m.Tick, s, m.Text})
			}
		}
	}()
	return out
}
