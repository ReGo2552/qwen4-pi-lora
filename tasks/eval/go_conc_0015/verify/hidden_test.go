package deskleases

import (
	"sync"
	"testing"
)

func TestRenewalSameName(t *testing.T) {
	o := New()
	first := o.Claim("cabinet", "reader")
	second := o.Claim("cabinet", "reader")
	if first.Revision == second.Revision {
		t.Fatal("reused claim")
	}
	if o.Release(first) {
		t.Fatal("superseded claim evicted its replacement")
	}
	if owner, ok := o.Owner("cabinet"); !ok || owner != "reader" {
		t.Fatal(owner, ok)
	}
	if !o.Release(second) || o.Release(Token{}) {
		t.Fatal("release")
	}
}
func TestShuffledCompletions(t *testing.T) {
	o := New()
	var stale []Token
	for i := 0; i < 18; i++ {
		stale = append(stale, o.Claim("A", "artist"))
	}
	latest := o.Claim("A", "artist")
	other := o.Claim("B", "artist")
	var wg sync.WaitGroup
	for _, v := range stale {
		wg.Add(1)
		go func(tk Token) {
			defer wg.Done()
			if o.Release(tk) {
				t.Error("old claim released")
			}
		}(v)
	}
	wg.Wait()
	if !o.Release(latest) || !o.Release(other) {
		t.Fatal("current claim lost")
	}
}
