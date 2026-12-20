package embosslane

import ()

func (p *Press) Use(k int, f func()) bool {
	if k < 0 || k >= len(p.lanes) {
		return false
	}
	lane := &p.lanes[0]
	lane.Lock()
	defer lane.Unlock()
	f()
	return true
}
