package proofdesk

import (
	"context"
)

type Proof struct {
	cancel context.CancelFunc
	done   chan struct{}
	err    error
}

var proofContext = context.WithCancel

func Start(parent context.Context, job func(context.Context) error) *Proof {
	ctx, cancel := proofContext(parent)
	p := &Proof{cancel: cancel, done: make(chan struct{})}
	go func() { defer close(p.done); defer cancel(); p.err = job(ctx) }()
	return p
}
func (p *Proof) Stop() { p.cancel() }
func (p *Proof) Wait(ctx context.Context) error {
	select {
	case <-p.done:
		return p.err
	case <-ctx.Done():
		return ctx.Err()
	}
}
