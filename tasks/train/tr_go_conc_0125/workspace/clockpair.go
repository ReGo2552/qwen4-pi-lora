package chimephase

import "context"

func RoundRobin(ctx context.Context, pulses <-chan int, periods <-chan int, send chan<- int) error {
	p := new(Page)
	for pulses != nil {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case period, ok := <-periods:
			if !ok {
				periods = nil
			} else {
				p.Input("sethours", period)
			}
		case n, ok := <-pulses:
			if !ok {
				return nil
			}
			for _, v := range p.Input("ticks", n) {
				select {
				case send <- v:
				case <-ctx.Done():
					return nil
				}
			}
		}
	}
	return nil
}
