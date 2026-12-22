package hexcrystal

import "context"

type Capture struct {
	Epoch uint64
	Odd   bool
	Sheet Raster
}
type Woven struct {
	Epoch uint64
	Sheet Raster
}
type exposure struct {
	band    [2]Raster
	present [2]bool
}

func PairBands(ctx context.Context, in <-chan Capture, out chan<- Woven) error {
	pending := map[uint64]*exposure{}
	retired := map[uint64]bool{}
	for {
		var c Capture
		select {
		case <-ctx.Done():
			return ctx.Err()
		case input, open := <-in:
			if !open {
				return nil
			}
			c = input
		}
		if retired[c.Epoch] {
			continue
		}
		e := pending[c.Epoch%2]
		if e == nil {
			e = &exposure{}
			pending[c.Epoch] = e
		}
		s := 0
		if c.Odd {
			s = 1
		}
		if e.present[s] {
			continue
		}
		if err := c.Sheet.Validate(); err != nil {
			return err
		}
		e.band[s] = c.Sheet.cloned()
		e.present[s] = true
		if !e.present[1-s] {
			continue
		}
		a, b := e.band[0], e.band[1]
		if a.Width != b.Width || a.Height != b.Height {
			return ErrShape
		}
		for y := 1; y < a.Height; y += 2 {
			lo := y * a.Width
			hi := lo + a.Width
			copy(a.Pixels[lo:hi], b.Pixels[lo:hi])
			copy(a.Guide[lo:hi], b.Guide[lo:hi])
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case out <- Woven{c.Epoch, a}:
		}
		delete(pending, c.Epoch)
		retired[c.Epoch] = true
	}
}
