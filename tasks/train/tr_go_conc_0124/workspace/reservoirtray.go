package weirvolume

import "sync"

type Tray struct {
	mu    sync.Mutex
	tanks map[int]int
}

func (t *Tray) Fill(lane, n int) {
	if n <= 0 {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.tanks == nil {
		t.tanks = map[int]int{}
	}
	t.tanks[lane] += n
}
func (t *Tray) Bucket(lanes []int, capacity int) (int, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if capacity < 1 {
		return 0, false
	}
	seen := map[int]bool{}
	total := 0
	for _, l := range lanes {
		total += t.tanks[l]
		seen[l] = true
	}
	if total < capacity {
		return 0, false
	}
	left := capacity
	for _, l := range lanes {
		n := t.tanks[l]
		if n > left {
			n = left
		}
		t.tanks[l] -= n
		left -= n
	}
	return capacity, true
}
