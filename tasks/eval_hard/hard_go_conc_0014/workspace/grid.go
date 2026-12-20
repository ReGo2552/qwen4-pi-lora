package rendergrid

import (
	"errors"
	"sync"
)

var ErrBusy = errors.New("grid is changing")
var ErrLayout = errors.New("invalid studios")

type Grid struct {
	mu              sync.Mutex
	names, proposed []string
	holds           map[int]int
	wake            chan struct{}
}
type Session struct {
	Key   int
	Owner string
	grid  *Grid
	once  sync.Once
}

func New(names []string) *Grid {
	return &Grid{names: append([]string(nil), names...), holds: map[int]int{}, wake: make(chan struct{})}
}
func (g *Grid) Status() ([]string, bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.names, g.proposed != nil
}
func (g *Grid) signal()              { close(g.wake); g.wake = make(chan struct{}) }
func owner(s []string, k int) string { return s[k%len(s)] }
func (g *Grid) moves(key int) bool {
	return g.proposed != nil && owner(g.names, key) != owner(g.proposed, key)
}
func (s *Session) Release() {
	s.once.Do(func() {
		g := s.grid
		g.mu.Lock()
		defer g.mu.Unlock()
		g.holds[s.Key]--
		if g.holds[s.Key] == 0 {
			delete(g.holds, s.Key)
		}
		g.signal()
	})
}
