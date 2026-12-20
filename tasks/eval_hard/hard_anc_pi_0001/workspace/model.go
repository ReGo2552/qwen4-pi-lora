package archive

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

type Ref struct {
	Shelf  string `json:"shelf"`
	Number string `json:"number"`
}
type Entry struct {
	Ref   Ref      `json:"ref"`
	Title string   `json:"title"`
	Year  int      `json:"year"`
	Tags  []string `json:"tags"`
}
type Link struct {
	From Ref    `json:"from"`
	To   Ref    `json:"to"`
	Kind string `json:"kind"`
}
type edge struct{ From, To, Kind string }
type Catalog struct {
	books map[string]Entry
	links map[edge]Link
}

func validField(s string) bool { return s != "" && strings.TrimSpace(s) == s }
func (r Ref) check() error {
	if !validField(r.Shelf) {
		return fmt.Errorf("invalid shelf %q", r.Shelf)
	}
	if !validField(r.Number) {
		return fmt.Errorf("invalid number %q", r.Number)
	}
	return nil
}
func (r Ref) key() string { return strconv.Itoa(len(r.Number)) + ":" + r.Number }
func (r Ref) less(s Ref) bool {
	if r.Shelf != s.Shelf {
		return r.Shelf < s.Shelf
	}
	return r.Number < s.Number
}
func normalTags(xs []string) ([]string, error) {
	set := map[string]bool{}
	for _, x := range xs {
		if !validField(x) {
			return nil, fmt.Errorf("invalid tag %q", x)
		}
		set[x] = true
	}
	out := make([]string, 0, len(set))
	for x := range set {
		out = append(out, x)
	}
	sort.Strings(out)
	return out, nil
}
func (v Entry) normal() (Entry, error) {
	if err := v.Ref.check(); err != nil {
		return Entry{}, err
	}
	if !validField(v.Title) {
		return Entry{}, fmt.Errorf("invalid title %q", v.Title)
	}
	if v.Year < 0 || v.Year > 9999 {
		return Entry{}, fmt.Errorf("invalid year %d", v.Year)
	}
	xs, err := normalTags(v.Tags)
	if err != nil {
		return Entry{}, err
	}
	v.Tags = xs
	return v, nil
}
func (v Entry) copy() Entry   { v.Tags = append([]string{}, v.Tags...); return v }
func (l Link) key() edge      { return edge{From: l.From.key(), To: l.To.key(), Kind: l.Kind} }
func New() *Catalog           { return &Catalog{books: map[string]Entry{}, links: map[edge]Link{}} }
func (c *Catalog) Count() int { return len(c.books) }
func (c *Catalog) Clone() *Catalog {
	out := New()
	for k, v := range c.books {
		out.books[k] = v.copy()
	}
	for k, v := range c.links {
		out.links[k] = v
	}
	return out
}
