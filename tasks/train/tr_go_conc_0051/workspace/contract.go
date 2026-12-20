package quietsink

import (
	"sync/atomic"
)

type LineFunc func(int)
type Hanger struct{ started atomic.Int64 }

func (h *Hanger) Started() int64 { return h.started.Load() }
