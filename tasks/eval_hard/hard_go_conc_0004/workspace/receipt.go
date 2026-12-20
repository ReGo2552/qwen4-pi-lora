package kilnwatch

func (c *Circuit) trip(tick int) { c.epoch++; c.mode = "open"; c.until = tick + c.cool; c.failed = 0 }
func (t *Ticket) Finish(ok bool, tick int) {
	t.once.Do(func() {
		c := t.c
		c.mu.Lock()
		defer c.mu.Unlock()
		if t.epoch > c.epoch {
			return
		}
		if t.probe {
			if !ok {
				c.trip(tick)
				return
			}
			c.epoch++
			c.mode = "closed"
			c.failed = 0
			return
		}
		if ok {
			return
		}
		c.failed++
		if c.failed >= c.limit {
			c.trip(tick)
		}
	})
}
