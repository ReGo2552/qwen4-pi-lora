package farewellreply

import (
	"context"
	"testing"
	"time"
)

func TestDepartedVisitor(t *testing.T) {
	d := New()
	server, stop := context.WithCancel(context.Background())
	defer stop()
	entered := make(chan struct{})
	release := make(chan struct{})
	go d.Serve(server, func(n int) int {
		if n == 1 {
			close(entered)
			<-release
		}
		return n + 1
	})
	ctx, leave := context.WithCancel(server)
	done := make(chan error, 1)
	go func() { _, e := d.Ask(ctx, 1); done <- e }()
	endedWithin(t, entered)
	leave()
	if receiveWithin(t, done) != context.Canceled {
		t.Fatal("not canceled")
	}
	close(release)
	second, fin := context.WithTimeout(server, 250*time.Millisecond)
	defer fin()
	v, e := d.Ask(second, 3)
	if e != nil || v != 4 {
		t.Fatal(v, e)
	}
}
