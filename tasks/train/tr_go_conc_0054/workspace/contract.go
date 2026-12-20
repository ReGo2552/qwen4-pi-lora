package coldtongs

import (
	"sync/atomic"
)

type Tongs struct{ busy atomic.Bool }

func (t *Tongs) InUse() bool { return t.busy.Load() }
