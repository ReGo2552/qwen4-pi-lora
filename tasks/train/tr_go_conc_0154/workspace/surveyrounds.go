package diamondrelay

import (
	"context"
	"errors"
	"sync"
)

func SurveyRounds(ctx context.Context, count int, in <-chan Raster, out chan<- []Raster) error {
	if count < 1 {
		return errors.New("empty survey packet")
	}
	for {
		packet := make([]Raster, 0, count)
		for len(packet) < count {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case f, ok := <-in:
				if !ok {
					if len(packet) > 0 {
						for len(packet) < count {
							packet = append(packet, packet[0])
						}
						continue
					}
					return nil
				}
				packet = append(packet, f)
			}
		}
		batch := make([]Raster, count)
		errs := make([]error, count)
		var wg sync.WaitGroup
		for i := range packet {
			wg.Add(1)
			go func(k int) { defer wg.Done(); batch[k], errs[k] = Develop(ctx, packet[k], 1, 2, nil) }(i)
		}
		wg.Wait()
		for _, e := range errs {
			if e != nil {
				return e
			}
		}
		select {
		case out <- batch:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}
