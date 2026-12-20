package ttlmenu

import (
	"testing"
	"time"
)

func TestMenuReplacement(t *testing.T) {
	now := time.Unix(100, 0)
	m := NewMenu(time.Minute, func() time.Time { return now })
	m.Put("p", "pear")
	now = now.Add(50 * time.Second)
	m.Put("p", "plum")
	now = now.Add(20 * time.Second)
	v, ok := m.Get("p")
	if !ok || v != "plum" {
		t.Fatal(v, ok)
	}
	if m.Prune() != 0 {
		t.Fatal("fresh entry pruned")
	}
}
