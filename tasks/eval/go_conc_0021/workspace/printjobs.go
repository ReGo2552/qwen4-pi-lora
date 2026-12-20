package printjobs

import (
	"sync"
)

type Job struct {
	ID       string
	Priority int
}
type waiting struct {
	job Job
	seq uint64
}
type Queue struct {
	mu    sync.Mutex
	seq   uint64
	items map[string]waiting
}

func New() *Queue { return &Queue{items: make(map[string]waiting)} }
func (q *Queue) Offer(id string, priority int) {
	q.mu.Lock()
	defer q.mu.Unlock()
	item := q.items[id]
	q.seq++
	item.seq = q.seq
	item.job = Job{ID: id, Priority: priority}
	q.items[id] = item
}
func (q *Queue) Cancel(id string) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	_, ok := q.items[id]
	delete(q.items, id)
	return ok
}
func (q *Queue) Len() int { q.mu.Lock(); defer q.mu.Unlock(); return len(q.items) }
func (q *Queue) Next() (Job, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	var best waiting
	found := false
	for _, it := range q.items {
		if !found || it.job.Priority > best.job.Priority || (it.job.Priority == best.job.Priority && it.seq < best.seq) {
			best = it
			found = true
		}
	}
	if found {
		delete(q.items, best.job.ID)
	}
	return best.job, found
}
