package punchlineexchange

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestCancelOneRegistrationWithoutDisturbingNext(t *testing.T) {
	d := New()
	ctx, stop := context.WithCancel(context.Background())
	a := submit(d, ctx, 7, "withdrawn")
	queued(t, d, 7)
	stop()
	if r := receipt(t, a); !errors.Is(r.err, context.Canceled) {
		t.Fatal(r)
	}
	active, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	b := submit(d, active, 7, "second")
	queued(t, d, 7)
	c := submit(d, active, 7, "third")
	if x, y := receipt(t, b), receipt(t, c); x.line != "third" || y.line != "second" || x.err != nil || y.err != nil {
		t.Fatal(x, y)
	}
}
func TestRetireDoesNotDeleteReusedTableNumber(t *testing.T) {
	d := New()
	gone, stop := context.WithCancel(context.Background())
	stop()
	old := &caller{ctx: gone}
	replacement := &caller{ctx: context.Background()}
	d.waiting[4] = replacement
	_, e := d.withdraw(4, old)
	if !errors.Is(e, context.Canceled) || d.waiting[4] != replacement {
		t.Fatal("old withdrawal evicted current registration")
	}
}
