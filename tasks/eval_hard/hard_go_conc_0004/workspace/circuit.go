package kilnwatch

import "sync"

type Circuit struct {
	mu                         sync.Mutex
	limit, cool, failed, until int
	mode                       string
	epoch                      uint64
}
type Ticket struct {
	c     *Circuit
	epoch uint64
	probe bool
	once  sync.Once
}

func New(threshold, cooldown int) *Circuit {
	return &Circuit{limit: max(1, threshold), cool: max(1, cooldown), mode: "closed"}
}
func (c *Circuit) State() string { c.mu.Lock(); defer c.mu.Unlock(); return c.mode }
func (c *Circuit) Admit(tick int) (*Ticket, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	switch c.mode {
	case "probe":
		return nil, false
	case "open":
		if tick <= c.until {
			return nil, false
		}
		c.mode = "probe"
		return &Ticket{c: c, epoch: c.epoch, probe: true}, true
	}
	return &Ticket{c: c, epoch: c.epoch}, true
}
