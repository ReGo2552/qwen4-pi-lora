package archive

import (
	"fmt"
	"sort"
)

func (c *Catalog) Insert(v Entry) error {
	v, err := v.normal()
	if err != nil {
		return err
	}
	k := v.Ref.key()
	if _, exists := c.books[k]; exists {
		return fmt.Errorf("duplicate entry %v", v.Ref)
	}
	c.books[k] = v
	return nil
}
func (c *Catalog) Update(v Entry) error {
	v, err := v.normal()
	if err != nil {
		return err
	}
	k := v.Ref.key()
	if _, exists := c.books[k]; !exists {
		return fmt.Errorf("unknown entry %v", v.Ref)
	}
	c.books[k] = v
	return nil
}
func (c *Catalog) Get(r Ref) (Entry, bool) {
	v, ok := c.books[r.key()]
	if !ok {
		return Entry{}, false
	}
	return v.copy(), true
}
func (c *Catalog) Remove(r Ref) error {
	if _, ok := c.books[r.key()]; !ok {
		return fmt.Errorf("unknown entry %v", r)
	}
	delete(c.books, r.key())
	for k, l := range c.links {
		if l.From == r || l.To == r {
			delete(c.links, k)
		}
	}
	return nil
}
func (c *Catalog) Entries() []Entry {
	out := make([]Entry, 0, len(c.books))
	for _, v := range c.books {
		out = append(out, v.copy())
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Ref.less(out[j].Ref) })
	return out
}
func (c *Catalog) Relate(l Link) error {
	if _, ok := c.books[l.From.key()]; !ok {
		return fmt.Errorf("unknown source %v", l.From)
	}
	if _, ok := c.books[l.To.key()]; !ok {
		return fmt.Errorf("unknown target %v", l.To)
	}
	if !validField(l.Kind) {
		return fmt.Errorf("invalid link kind")
	}
	k := l.key()
	if _, ok := c.links[k]; ok {
		return fmt.Errorf("duplicate link")
	}
	c.links[k] = l
	return nil
}
func (c *Catalog) Unrelate(l Link) error {
	if _, ok := c.links[l.key()]; !ok {
		return fmt.Errorf("missing link")
	}
	delete(c.links, l.key())
	return nil
}
func (c *Catalog) Links() []Link {
	out := make([]Link, 0, len(c.links))
	for _, l := range c.links {
		out = append(out, l)
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.From != b.From {
			return a.From.less(b.From)
		}
		if a.To != b.To {
			return a.To.less(b.To)
		}
		return a.Kind < b.Kind
	})
	return out
}
func (c *Catalog) Refile(from, to Ref) error {
	v, ok := c.Get(from)
	if !ok {
		return fmt.Errorf("unknown entry %v", from)
	}
	if err := to.check(); err != nil {
		return err
	}
	if from == to {
		return nil
	}
	if _, exists := c.Get(to); exists {
		return fmt.Errorf("occupied destination %v", to)
	}
	related := c.Links()
	delete(c.books, from.key())
	v.Ref = to
	c.books[to.key()] = v
	for _, l := range related {
		if l.From != from && l.To != from {
			continue
		}
		delete(c.links, l.key())
		if l.From == from {
			l.From = to
		}
		if l.To == from && l.From == from {
			l.To = to
		}
		c.links[l.key()] = l
	}
	return nil
}
