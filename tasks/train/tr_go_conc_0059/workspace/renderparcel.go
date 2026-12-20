package renderparcel

import ()

func (r Raster) Submit(p []byte) <-chan int {
	src := p
	done := make(chan int, 1)
	go func() {
		defer close(done)
		<-r.Gate
		sum := 0
		for _, b := range src {
			sum += int(b)
		}
		done <- sum
	}()
	return done
}
