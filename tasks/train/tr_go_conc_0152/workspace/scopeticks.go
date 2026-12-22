package wirepulse

import "context"

type Probe struct {
	Tick  int
	Label string
	Frame Raster
}

func ScopeTicks(ctx context.Context, r Raster, lanes int, requests <-chan []string, out chan<- Probe) error {
	tick := 0
	cur := r.cloned()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case group, ok := <-requests:
			if !ok {
				return nil
			}
			if len(group) == 0 {
				continue
			}
			next, err := Develop(ctx, cur, 1, lanes, nil)
			if err != nil {
				return err
			}
			tick++
			sent := map[string]bool{}
			for _, label := range group {
				if sent[label] {
					break
				}
				sent[label] = true
				select {
				case out <- Probe{tick, label, next.cloned()}:
				case <-ctx.Done():
					return ctx.Err()
				}
			}
			cur = next
		}
	}
}
