package registerfork

import (
	"context"
	"errors"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestInvalidRequestsNeverLaunch(t *testing.T) {
	for _, q := range []Query{{Start: -1}, {Alternate: 64}, {Target: 80}, {Limit: 13}, {Limit: -1}, {Dial: 4}, {Dial: -1}} {
		called := false
		ans, e := Inspect(context.Background(), q, 4, func(context.Context, int) error { called = true; return nil })
		if called || e != ErrQuery || ans.Depth != -1 {
			t.Errorf("%+v => %v %v called=%v", q, ans, e, called)
		}
	}
}
func TestEachMechanicalCardScannedOnce(t *testing.T) {
	for _, w := range []int{0, 1, 2, 7, 90} {
		q := Query{Start: 5, Alternate: 9, Target: 2, Limit: 4, Dial: 1}
		var hits [64]int
		var m sync.Mutex
		slow, e := Inspect(context.Background(), q, w, func(_ context.Context, s int) error { m.Lock(); defer m.Unlock(); hits[s]++; return nil })
		if e != nil {
			t.Fatal(e)
		}
		serial, e := Inspect(context.Background(), q, 1, nil)
		if e != nil || serial.Depth != slow.Depth || !slices.Equal(serial.Values, slow.Values) {
			t.Fatalf("width %d changed report: %v vs %v", w, slow, serial)
		}
		for i, n := range hits {
			if n != 1 {
				t.Errorf("width %d state %d probed %d times", w, i, n)
			}
		}
	}
}
func TestScanningFailureStopsAllWorkers(t *testing.T) {
	c, stop := context.WithTimeout(context.Background(), 2*time.Second)
	defer stop()
	var arrived, exits atomic.Int32
	gate := make(chan struct{})
	fail := errors.New("dial inspection refused")
	got, err := Inspect(c, Query{Start: 1, Target: 2, Limit: 4}, 3, func(ctx context.Context, id int) error {
		defer exits.Add(1)
		n := arrived.Add(1)
		if n == 3 {
			close(gate)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-gate:
		}
		if n == 1 {
			return fail
		}
		<-ctx.Done()
		return ctx.Err()
	})
	if err != fail || arrived.Load() != exits.Load() || exits.Load() < 3 || got.Depth != -1 {
		t.Fatalf("missing failure/join: %v in=%d out=%d answer=%v", err, arrived.Load(), exits.Load(), got)
	}
}
func TestCanceledBeforeEnumeration(t *testing.T) {
	ctx, stop := context.WithCancel(context.Background())
	stop()
	for _, w := range []int{1, 8} {
		ans, e := Inspect(ctx, Query{}, w, nil)
		if e != context.Canceled || ans.Depth != -1 {
			t.Fatalf("w=%d %v %v", w, ans, e)
		}
	}
}
