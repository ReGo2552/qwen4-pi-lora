package newsdesk

import (
	"slices"
	"sync"
	"testing"
)

func TestAnotherRoomContinues(t *testing.T) {
	d := New()
	k, a := d.Follow(2)
	h, b := d.Follow(3)
	if d.Post("first") != 2 || !d.Unfollow(k) {
		t.Fatal("setup")
	}
	if d.Post("second") != 1 {
		t.Fatal("unfollow removed another subscriber")
	}
	if x := <-a; x != "first" {
		t.Fatal(x)
	}
	if _, ok := <-a; ok {
		t.Fatal("not closed")
	}
	if !d.Unfollow(h) {
		t.Fatal("second subscriber missing")
	}
	var got []string
	for s := range b {
		got = append(got, s)
	}
	if !slices.Equal(got, []string{"first", "second"}) {
		t.Fatal(got)
	}
}
func TestPostAndUnsubscribe(t *testing.T) {
	d := New()
	keepers, out := d.Follow(48)
	var wg sync.WaitGroup
	for i := 0; i < 12; i++ {
		id, _ := d.Follow(1)
		wg.Add(1)
		go func(id int) { defer wg.Done(); d.Post("print"); d.Unfollow(id) }(id)
	}
	wg.Wait()
	if !d.Unfollow(keepers) {
		t.Fatal("keeper removed")
	}
	n := 0
	for range out {
		n++
	}
	if n != 12 {
		t.Fatal(n)
	}
}
