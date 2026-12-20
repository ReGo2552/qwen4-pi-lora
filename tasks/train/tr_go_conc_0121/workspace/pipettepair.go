package syringelevel

import "sync"

type Pipettes struct {
	mu          sync.Mutex
	left, right Page
}

func (z *Pipettes) Configure(a, b, fill int) {
	z.mu.Lock()
	defer z.mu.Unlock()
	z.left.Input("cap", a)
	z.right.Input("cap", b)
	z.left.Input("draw", fill)
}
func (z *Pipettes) Pour(n int) int {
	z.mu.Lock()
	defer z.mu.Unlock()
	if n <= 0 {
		return 0
	}
	if z.left.vol < n {
		n = z.left.vol
	}
	z.left.Input("drip", n)
	z.right.Input("draw", n)
	return n
}
func (z *Pipettes) Levels() (int, int) {
	z.mu.Lock()
	defer z.mu.Unlock()
	return z.left.vol, z.right.vol
}
