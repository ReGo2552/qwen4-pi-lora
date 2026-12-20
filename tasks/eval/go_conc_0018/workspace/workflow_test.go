package newsdesk

import (
	"testing"
)

type mailbox struct {
	id int
	in <-chan string
}

func openMailbox(d *Desk, cap int) mailbox { id, in := d.Follow(cap); return mailbox{id, in} }
func backlog(c <-chan string) []string {
	var m []string
	for item := range c {
		m = append(m, item)
	}
	return m
}
func TestEveningEdition(t *testing.T) {
	d := New()
	lead := openMailbox(d, 2)
	late := openMailbox(d, 1)
	if n := d.Post("doors open"); n != 2 {
		t.Fatal("first run", n)
	}
	if n := d.Post("first reading"); n != 1 {
		t.Fatal("slow mailbox should not block compositor", n)
	}
	got := <-late.in
	if got != "doors open" {
		t.Fatal(got)
	}
	if n := d.Post("at capacity"); n != 1 {
		t.Fatal("only the late mailbox has room", n)
	}
	if line := <-lead.in; line != "doors open" {
		t.Fatal(line)
	}
	if line := <-lead.in; line != "first reading" {
		t.Fatal(line)
	}
	if line := <-late.in; line != "at capacity" {
		t.Fatal(line)
	}
	if !d.Unfollow(lead.id) {
		t.Fatal("closing lead mailbox")
	}
	if got := backlog(lead.in); len(got) != 0 {
		t.Fatal(got)
	}
}
func TestPostWithNoSubscribers(t *testing.T) {
	d := New()
	if d.Post("archive") != 0 || d.Unfollow(42) {
		t.Fatal("empty desk delivered a message")
	}
}
