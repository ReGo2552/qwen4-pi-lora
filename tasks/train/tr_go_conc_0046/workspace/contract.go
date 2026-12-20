package wipepad

import ()

type Pad struct{ idle chan []byte }

func New(n int) *Pad { p := &Pad{make(chan []byte, 1)}; p.idle <- make([]byte, n); return p }
