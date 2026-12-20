package archive

import (
	"encoding/csv"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
)

type Filter struct {
	Shelf, Tag, Text string
	FromYear, ToYear int
}

func (f Filter) Match(v Entry) bool {
	if f.Shelf != "" && v.Ref.Shelf != f.Shelf {
		return false
	}
	if f.FromYear != 0 && v.Year < f.FromYear {
		return false
	}
	if f.ToYear != 0 && v.Year > f.ToYear {
		return false
	}
	if f.Text != "" && !strings.Contains(strings.ToLower(v.Title), strings.ToLower(f.Text)) {
		return false
	}
	if f.Tag != "" {
		i := sort.SearchStrings(v.Tags, f.Tag)
		if i >= len(v.Tags) || v.Tags[i] != f.Tag {
			return false
		}
	}
	return true
}
func (c *Catalog) Select(f Filter) []Entry {
	out := []Entry{}
	for _, v := range c.Entries() {
		if f.Match(v) {
			out = append(out, v)
		}
	}
	return out
}

type ShelfSummary struct {
	Shelf                       string
	Entries, Incoming, Outgoing int
	Earliest, Latest            int
}

func (c *Catalog) Summaries() []ShelfSummary {
	by := map[string]*ShelfSummary{}
	for _, v := range c.Entries() {
		s := by[v.Ref.Shelf]
		if s == nil {
			s = &ShelfSummary{Shelf: v.Ref.Shelf, Earliest: v.Year, Latest: v.Year}
			by[v.Ref.Shelf] = s
		}
		s.Entries++
		if v.Year < s.Earliest {
			s.Earliest = v.Year
		}
		if v.Year > s.Latest {
			s.Latest = v.Year
		}
	}
	for _, l := range c.links {
		if s := by[l.From.Shelf]; s != nil {
			s.Outgoing++
		}
		if s := by[l.To.Shelf]; s != nil {
			s.Incoming++
		}
	}
	out := make([]ShelfSummary, 0, len(by))
	for _, s := range by {
		out = append(out, *s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Shelf < out[j].Shelf })
	return out
}
func (c *Catalog) Reach(start Ref, kind string, depth int) ([]Ref, error) {
	if _, ok := c.Get(start); !ok {
		return nil, fmt.Errorf("unknown start")
	}
	if depth < 0 {
		return nil, fmt.Errorf("negative depth")
	}
	seen := map[Ref]bool{start: true}
	front := []Ref{start}
	all := []Ref{}
	links := c.Links()
	for hop := 0; hop < depth && len(front) > 0; hop++ {
		next := []Ref{}
		for _, r := range front {
			for _, l := range links {
				if l.From != r || (kind != "" && l.Kind != kind) || seen[l.To] {
					continue
				}
				seen[l.To] = true
				next = append(next, l.To)
			}
		}
		sort.Slice(next, func(i, j int) bool { return next[i].less(next[j]) })
		all = append(all, next...)
		front = next
	}
	return all, nil
}
func (c *Catalog) WriteCSV(w io.Writer, f Filter) error {
	o := csv.NewWriter(w)
	if err := o.Write([]string{"shelf", "number", "title", "year", "tags"}); err != nil {
		return err
	}
	for _, v := range c.Select(f) {
		if err := o.Write([]string{v.Ref.Shelf, v.Ref.Number, v.Title, strconv.Itoa(v.Year), strings.Join(v.Tags, ";")}); err != nil {
			return err
		}
	}
	o.Flush()
	return o.Error()
}
