package trialpulse

import (
	"context"
	"errors"
	"testing"
)

func TestNoSparePulse(t *testing.T) {
	c := make(chan struct{})
	close(c)
	e := errors.New("sticky")
	calls := 0
	if got := Try(context.Background(), c, 3, func(n int) error { calls++; return e }); got != e || calls != 1 {
		t.Fatal(got, calls)
	}
}
func TestPulseTriggersSecondApplication(t *testing.T) {
	impulse := make(chan struct{}, 1)
	impulse <- struct{}{}
	mark := errors.New("wet")
	got := Try(context.Background(), impulse, 2, func(j int) error {
		if j == 1 {
			return mark
		}
		return nil
	})
	if got != nil {
		t.Fatalf("scheduled retry was skipped: %v", got)
	}
}
