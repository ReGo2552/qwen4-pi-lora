package draftpage

import (
	"testing"
)

// A cursor keeps the revision currently shown in each editor window.
type editingWindow struct {
	p       *Page
	display Draft
}

func openWindow(p *Page) *editingWindow { return &editingWindow{p: p, display: p.Read()} }
func (w *editingWindow) save(title, body string) bool {
	updated, ok := w.p.Commit(w.display.Version, title, body)
	w.display = updated
	return ok
}
func (w *editingWindow) refresh() { w.display = w.p.Read() }
func TestOneEditorCanSaveAgain(t *testing.T) {
	p := New("program", "morning")
	w := openWindow(p)
	if w.display.Version != 1 {
		t.Fatal(w.display)
	}
	edits := []struct{ title, body string }{{"program", "afternoon"}, {"schedule", "afternoon"}, {"schedule", ""}}
	for i, edit := range edits {
		if !w.save(edit.title, edit.body) {
			t.Fatalf("revision %d unexpectedly rejected", i)
		}
		if w.display.Version != uint64(i+2) || w.display.Title != edit.title || w.display.Body != edit.body {
			t.Fatalf("revision %d: %+v", i, w.display)
		}
	}
}
func TestWindowIndependentRefresh(t *testing.T) {
	p := New("menu", "dishes")
	before := openWindow(p)
	other := openWindow(p)
	if !other.save("late menu", "soup") {
		t.Fatal("save")
	}
	if before.display.Title != "menu" || other.display.Title != "late menu" {
		t.Fatal(before.display, other.display)
	}
	before.refresh()
	if before.display != other.display {
		t.Fatal(before.display, other.display)
	}
}
func TestUnchangedTextStillCreatesRevision(t *testing.T) {
	p := New("a", "b")
	w := openWindow(p)
	one := w.display
	if !w.save(one.Title, one.Body) || w.display.Version != one.Version+1 {
		t.Fatal(w.display)
	}
}
func TestIndependentDocumentsMayShareRevision(t *testing.T) {
	a, b := New("left", "one"), New("right", "two")
	v := a.Read().Version
	if _, ok := a.Commit(v, "red", "one"); !ok {
		t.Fatal("left document")
	}
	if d := b.Read(); d.Title != "right" || d.Version != v {
		t.Fatal("shared revision clock", d)
	}
}
