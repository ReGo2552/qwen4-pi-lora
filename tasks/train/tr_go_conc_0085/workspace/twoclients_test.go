package proofsieve

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestSupervisorStopsReviewIndependently(t *testing.T) {
	m := New()
	m.Patch(opening...)
	s, stop := context.WithCancelCause(context.Background())
	cause := errors.New("supervisor left")
	done := make(chan error, 1)
	go func() { _, e := m.PairReview(context.Background(), s, inquiry); done <- e }()
	stop(cause)
	select {
	case err := <-done:
		if !errors.Is(err, cause) {
			t.Fatalf("supervisor cause lost: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("review did not stop")
	}
}
