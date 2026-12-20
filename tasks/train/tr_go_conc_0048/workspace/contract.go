package quiltbits

import (
	"sync/atomic"
)

type Panel struct{ word atomic.Uint32 }

func (p *Panel) Mask() uint32 { return p.word.Load() }
