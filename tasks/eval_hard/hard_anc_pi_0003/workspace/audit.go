package racks

import (
	"encoding/csv"
	"fmt"
	"io"
	"sort"
	"strconv"
)

type Line struct {
	Rack  string `json:"rack"`
	Item  string `json:"item"`
	Units int    `json:"units"`
}
type Diff struct {
	Rack   string `json:"rack"`
	Item   string `json:"item"`
	Before int    `json:"before"`
	After  int    `json:"after"`
}
type Summary struct {
	Rack     string
	Label    string
	Capacity int
	Units    int
	Distinct int
	Free     int
}

func (l *Ledger) Lines() []Line {
	out := []Line{}
	for _, r := range l.Racks() {
		names := []string{}
		for k := range r.Stock {
			names = append(names, k)
		}
		sort.Strings(names)
		for _, k := range names {
			out = append(out, Line{r.ID, k, r.Stock[k]})
		}
	}
	return out
}
func (l *Ledger) Summaries() []Summary {
	out := []Summary{}
	for _, r := range l.Racks() {
		out = append(out, Summary{r.ID, r.Label, r.Capacity, r.Used(), len(r.Stock), r.Free()})
	}
	return out
}
func (l *Ledger) Totals() map[string]int {
	m := map[string]int{}
	for _, v := range l.Lines() {
		m[v.Item] += v.Units
	}
	return m
}
func (l *Ledger) Since(n int) ([]Diff, error) {
	other := l.Fork()
	if err := other.Seek(n); err != nil {
		return nil, err
	}
	out := []Diff{}
	for _, r := range l.Racks() {
		old := other.live[r.ID]
		keys := map[string]bool{}
		for k := range old.Stock {
			keys[k] = true
		}
		for k := range r.Stock {
			keys[k] = true
		}
		names := []string{}
		for k := range keys {
			names = append(names, k)
		}
		sort.Strings(names)
		for _, k := range names {
			if old.Stock[k] != r.Stock[k] {
				out = append(out, Diff{r.ID, k, old.Stock[k], r.Stock[k]})
			}
		}
	}
	return out, nil
}
func (l *Ledger) Related(rack, item string) []string {
	out := []string{}
	for _, t := range l.log[:l.cursor] {
		for _, x := range t.Legs {
			if (rack == "" || x.From == rack || x.To == rack) && (item == "" || x.Item == item) {
				out = append(out, t.ID)
				break
			}
		}
	}
	return out
}
func (l *Ledger) CSV(w io.Writer) error {
	b := csv.NewWriter(w)
	if err := b.Write([]string{"rack", "item", "units"}); err != nil {
		return err
	}
	for _, line := range l.Lines() {
		if err := b.Write([]string{line.Rack, line.Item, strconv.Itoa(line.Units)}); err != nil {
			return err
		}
	}
	b.Flush()
	return b.Error()
}
func (l *Ledger) VerifyTotals() error {
	base, err := New(sortedRacks(l.origin))
	if err != nil {
		return err
	}
	before := base.Totals()
	after := l.Totals()
	if len(before) != len(after) {
		return fmt.Errorf("item kinds changed")
	}
	for k, n := range before {
		if after[k] != n {
			return fmt.Errorf("total changed for %s", k)
		}
	}
	return nil
}
