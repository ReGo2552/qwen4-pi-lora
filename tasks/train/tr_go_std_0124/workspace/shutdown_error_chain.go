package shutdownerrorchain

import (
	"context"
)

type ListenerService interface {
	Shutdown(context.Context) error
	Close() error
}

func Quiesce(ctx context.Context, s ListenerService, ready func(bool)) error {
	ready(false)
	if err := s.Shutdown(ctx); err != nil {
		_ = s.Close()
		return err
	}
	return nil
}
