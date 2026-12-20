package oilstencil

import (
	"io"
	"sync"
)

type Port struct {
	mu sync.Mutex
	r  io.ReadSeeker
}

func New(r io.ReadSeeker) *Port { return &Port{r: r} }
