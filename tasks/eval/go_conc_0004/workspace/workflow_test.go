package ttlmenu

import (
	"slices"
	"testing"
	"time"
)

func TestCafeMorning(t *testing.T) {
	now := time.Unix(700, 0)
	m := NewMenu(time.Hour, func() time.Time { return now })
	m.Put("soup", "pumpkin")
	m.Put("tea", "mint")
	now = now.Add(45 * time.Minute)
	m.Put("tea", "herbal")
	m.Put("pie", "apple")
	now = now.Add(20 * time.Minute)
	if keys := m.Keys(); !slices.Equal(keys, []string{"pie", "tea"}) {
		t.Fatal("available items", keys)
	}
	if _, ok := m.Get("soup"); ok {
		t.Fatal("expired soup")
	}
	if got, ok := m.Get("tea"); !ok || got != "herbal" {
		t.Fatal(got, ok)
	}
	if got := m.Prune(); got != 1 {
		t.Fatal("cleanup removed", got)
	}
	now = now.Add(2 * time.Hour)
	if got := m.Prune(); got != 2 {
		t.Fatal("evening cleanup", got)
	}
	if len(m.Keys()) != 0 || m.Prune() != 0 {
		t.Fatal("empty board not stable")
	}
}
