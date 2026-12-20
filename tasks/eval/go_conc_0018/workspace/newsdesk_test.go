package newsdesk

import (
	"testing"
)

func TestFullMailbox(t *testing.T) {
	d := New()
	id, out := d.Follow(1)
	if d.Post("cover") != 1 || d.Post("photo") != 0 || !d.Unfollow(id) || d.Unfollow(id) {
		t.Fatal("mailbox state")
	}
	if s := <-out; s != "cover" {
		t.Fatal(s)
	}
	if _, ok := <-out; ok {
		t.Fatal("still open")
	}
}
