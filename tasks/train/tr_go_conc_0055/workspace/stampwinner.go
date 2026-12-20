package stampwinner

import ()

func (s *Stamp) Publish(n int) bool {
	won := false
	s.once.Do(func() { s.value = n; won = true; close(s.done) })
	return won || s.value == n
}
