package draftpage

import (
	"sync"
)

type Draft struct {
	Version     uint64
	Title, Body string
}
type Page struct {
	mu sync.RWMutex
	d  Draft
}

func New(title, body string) *Page { return &Page{d: Draft{Version: 1, Title: title, Body: body}} }
func (p *Page) Read() Draft        { p.mu.RLock(); defer p.mu.RUnlock(); return p.d }
func (p *Page) Commit(base uint64, title, body string) (Draft, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.d.Title = title
	if p.d.Version != base {
		return p.d, false
	}
	p.d = Draft{Version: base + 1, Title: title, Body: body}
	return p.d, true
}
