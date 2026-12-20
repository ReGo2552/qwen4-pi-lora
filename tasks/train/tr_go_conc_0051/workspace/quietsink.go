package quietsink

import (
	"sync"
)

func (h *Hanger) Run(items <-chan int, n int, work LineFunc, finish func()) {
	if n < 1 {
		n = 1
	}
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for x := range items {
				h.started.Add(1)
				work(x)
			}
		}()
	}
	finish()
	wg.Wait()
}
