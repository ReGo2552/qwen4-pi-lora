package shutdownerrorchain

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"testing"
)

type probeService struct {
	stop  func(context.Context) error
	close func() error
}

func (s probeService) Shutdown(ctx context.Context) error { return s.stop(ctx) }
func (s probeService) Close() error                       { return s.close() }

func ShutdownErrorChain(raw string) (string, error) {

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if strings.Contains(raw, "cancel") {
		cancel()
	}
	errStop, errClose := errors.New("stop"), errors.New("close")
	var log []string
	s := probeService{func(c context.Context) error {
		v := "stop"
		if c.Err() != nil {
			v = "canceled"
		}
		log = append(log, v)
		if strings.Contains(raw, "fail") {
			return errStop
		}
		return nil
	}, func() error {
		log = append(log, "close")
		if strings.Contains(raw, "both") {
			return errClose
		}
		return nil
	}}
	e := Quiesce(ctx, s, func(b bool) { log = append(log, strconv.FormatBool(b)) })
	return fmt.Sprintf("%s/%t/%t", strings.Join(log, ","), errors.Is(e, errStop), errors.Is(e, errClose)), nil

}
func TestRegularBothFailures(t *testing.T) {
	input := "fail both"
	got, err := ShutdownErrorChain(input)
	if err != nil {
		t.Fatalf("both failures: %v", err)
	}
	const expected = "false,stop,close/true/true"
	if got != expected {
		t.Errorf("both failures: got %q; want %q", got, expected)
	}
}

func TestRegularGraceful(t *testing.T) {
	input := "ok"
	got, err := ShutdownErrorChain(input)
	if err != nil {
		t.Fatalf("graceful: %v", err)
	}
	const expected = "false,stop/false/false"
	if got != expected {
		t.Errorf("graceful: got %q; want %q", got, expected)
	}
}

func TestRegularStopFailure(t *testing.T) {
	input := "fail"
	got, err := ShutdownErrorChain(input)
	if err != nil {
		t.Fatalf("stop failure: %v", err)
	}
	const expected = "false,stop,close/true/false"
	if got != expected {
		t.Errorf("stop failure: got %q; want %q", got, expected)
	}
}
