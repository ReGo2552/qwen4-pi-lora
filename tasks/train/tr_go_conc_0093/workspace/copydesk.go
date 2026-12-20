package pagecorners

import "sync"

type CopyDesk struct {
	mu     sync.Mutex
	sheets []Sheet
}

func (d *CopyDesk) File(m *Mount) {
	s := m.Sheet()
	d.mu.Lock()
	defer d.mu.Unlock()
	d.sheets = append(d.sheets, s)
}
func (d *CopyDesk) Pop() (Sheet, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if len(d.sheets) == 0 {
		return Sheet{}, false
	}
	n := len(d.sheets) - 1
	s := d.sheets[n]
	d.sheets = d.sheets[:n]
	return s, true
}
