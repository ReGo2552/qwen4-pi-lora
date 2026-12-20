package punchlineexchange

import "context"

// Trade exchanges the two slips; the writer who registers first waits for a partner.
func (t *Table) Trade(ctx context.Context, id int, mine string) (string, error) {
	t.mu.Lock()
	if e := ctx.Err(); e != nil {
		t.mu.Unlock()
		return "", e
	}
	old := t.waiting[id]
	if old != nil && old.ctx.Err() == nil {
		delete(t.waiting, id)
		old.partner = mine
		old.paired = true
		close(old.ready)
		theirs := mine
		t.mu.Unlock()
		return theirs, nil
	}
	current := &caller{mine: mine, ctx: ctx, ready: make(chan struct{})}
	t.waiting[id] = current
	t.mu.Unlock()
	select {
	case <-current.ready:
		return current.partner, nil
	case <-ctx.Done():
		return t.withdraw(id, current)
	}
}
