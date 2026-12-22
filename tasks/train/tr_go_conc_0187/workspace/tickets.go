package lanternprism

import (
	"context"
	"errors"
	"sync"
)

type Levels [6]int
type Command struct {
	A, B, N, Lane int
	Seal          bool
}
type Ticket struct {
	id     uint64
	ready  chan struct{}
	levels Levels
	err    error
}

func (t *Ticket) ID() uint64 { return t.id }
func (t *Ticket) Wait(ctx context.Context) (Levels, error) {
	select {
	case <-t.ready:
		return t.levels, t.err
	case <-ctx.Done():
		return Levels{}, ctx.Err()
	}
}

var ErrWithdrawn = errors.New("ticket withdrawn")

type entry struct {
	id     uint64
	cmd    Command
	ticket *Ticket
}
type Desk struct {
	mu             sync.Mutex
	levels         Levels
	pending        []entry
	next, bypassID uint64
	lastLane       int
}

func Open(initial Levels) *Desk       { return &Desk{levels: initial, lastLane: 2} }
func (d *Desk) Install(levels Levels) { d.mu.Lock(); defer d.mu.Unlock(); d.levels = levels }
func (d *Desk) View() Levels          { d.mu.Lock(); defer d.mu.Unlock(); return d.levels }
func (d *Desk) Pending() []uint64 {
	d.mu.Lock()
	defer d.mu.Unlock()
	out := make([]uint64, len(d.pending))
	for i, row := range d.pending {
		out[i] = row.id
	}
	return out
}
func (d *Desk) Offer(q Command) *Ticket {
	if q.A < 0 || q.A >= 6 || q.B < 0 || q.B >= 6 || q.N < 1 || q.N > 8 || q.Lane < 0 || q.Lane > 2 {
		return nil
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.next++
	t := &Ticket{id: d.next, ready: make(chan struct{})}
	d.pending = append(d.pending, entry{d.next, q, t})
	return t
}
func (d *Desk) Withdraw(id uint64) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	for i, row := range d.pending {
		if row.id == id {
			row.ticket.err = ErrWithdrawn
			close(row.ticket.ready)
			copy(d.pending[i:], d.pending[i+1:])
			d.pending = d.pending[:len(d.pending)-1]
			return true
		}
	}
	return false
}

type grant struct {
	index  int
	levels Levels
}
type transform func(Levels, Command) (Levels, bool)

func (d *Desk) Pulse() []uint64 { return d.commit(apply) }
func (d *Desk) commit(step transform) []uint64 {
	d.mu.Lock()
	defer d.mu.Unlock()
	batch := d.choose(step)
	if len(batch) == 0 {
		return nil
	}
	served := make(map[int]bool, len(batch))
	ids := make([]uint64, 0, len(batch))
	for _, g := range batch {
		row := d.pending[g.index]
		served[g.index] = true
		ids = append(ids, row.id)
		row.ticket.levels = g.levels
		close(row.ticket.ready)
		d.levels = g.levels
	}
	keep := d.pending[:0]
	for i, row := range d.pending {
		if !served[i] {
			keep = append(keep, row)
		}
	}
	d.pending = keep
	return ids
}
func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
