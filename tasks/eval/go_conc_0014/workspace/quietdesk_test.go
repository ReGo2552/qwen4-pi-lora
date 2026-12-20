package quietdesk

import (
	"slices"
	"testing"
	"time"
)

func TestOneNotice(t *testing.T) {
	at := time.Unix(100, 0)
	d := New(time.Minute)
	d.Change(at, "b", "ready")
	if d.Pending() != 1 || len(d.Due(at)) != 0 {
		t.Fatal("early")
	}
	got := d.Due(at.Add(time.Minute))
	if !slices.Equal(got, []Card{{"b", "ready"}}) || d.Pending() != 0 {
		t.Fatal(got)
	}
}
