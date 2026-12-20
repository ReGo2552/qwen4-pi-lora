package printlane

import "sync"

type Job struct {
	ID     int
	Key    string
	Urgent bool
}
type Claim struct {
	Job  Job
	s    *Board
	once sync.Once
}
type Board struct {
	mu                 sync.Mutex
	seq, burst, streak int
	sealed             bool
	jobs               []Job
	busy               map[string]int
	changed            chan struct{}
}

func New(burst int) *Board {
	return &Board{burst: max(1, burst), busy: map[string]int{}, changed: make(chan struct{})}
}
func (b *Board) signal() { close(b.changed); b.changed = make(chan struct{}) }
func (b *Board) Offer(key string, urgent bool) int {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.sealed {
		return 0
	}
	b.seq++
	b.jobs = append(b.jobs, Job{b.seq, key, urgent})
	b.signal()
	return b.seq
}
func (b *Board) Cancel(id int) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	for i, j := range b.jobs {
		if j.ID == id {
			b.jobs = append(b.jobs[:i], b.jobs[i+1:]...)
			b.signal()
			return true
		}
	}
	return false
}
func (b *Board) Seal() { b.mu.Lock(); defer b.mu.Unlock(); b.sealed = true; b.signal() }
func (c *Claim) Finish() {
	c.once.Do(func() { b := c.s; b.mu.Lock(); defer b.mu.Unlock(); delete(b.busy, c.Job.Key); b.signal() })
}
