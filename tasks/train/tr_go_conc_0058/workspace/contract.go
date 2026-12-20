package embosslane

import (
	"sync"
)

type Press struct{ lanes []sync.Mutex }

func New(n int) *Press { return &Press{lanes: make([]sync.Mutex, max(0, n))} }
