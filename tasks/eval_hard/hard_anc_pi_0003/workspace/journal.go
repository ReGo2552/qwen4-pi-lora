package racks

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
)

func reverse(xs []Leg) []Leg {
	out := make([]Leg, 0, len(xs))
	for i := len(xs) - 1; i >= 0; i-- {
		x := xs[i]
		x.From, x.To = x.To, x.From
		out = append(out, x)
	}
	return out
}
func (l *Ledger) Undo() (Ticket, error) {
	if l.cursor <= 0 {
		return Ticket{}, fmt.Errorf("nothing to undo")
	}
	last := l.log[l.cursor-1]
	next, err := settle(l.live, reverse(last.Legs[:1]))
	if err != nil {
		return Ticket{}, err
	}
	l.live = next
	l.cursor--
	return copyTicket(last), nil
}
func (l *Ledger) Redo() (Ticket, error) {
	if l.cursor >= len(l.log) {
		return Ticket{}, fmt.Errorf("nothing to redo")
	}
	t := l.log[l.cursor]
	next, err := settle(l.live, t.Legs)
	if err != nil {
		return Ticket{}, err
	}
	l.live = next
	l.cursor++
	return copyTicket(t), nil
}
func (l *Ledger) Seek(n int) error {
	if n < 0 || n > len(l.log) {
		return fmt.Errorf("cursor %d outside history", n)
	}
	for l.cursor > n {
		if _, err := l.Undo(); err != nil {
			return err
		}
	}
	for l.cursor < n {
		if _, err := l.Redo(); err != nil {
			return err
		}
	}
	return nil
}

type Document struct {
	Version int      `json:"version"`
	Initial []Rack   `json:"initial"`
	Tickets []Ticket `json:"tickets"`
	Cursor  int      `json:"cursor"`
}

func (l *Ledger) Document() Document {
	return Document{1, sortedRacks(l.origin), l.History(), l.cursor}
}
func (l *Ledger) Save(w io.Writer) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(l.Document())
}
func Load(r io.Reader) (*Ledger, error) {
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	var doc Document
	if err := dec.Decode(&doc); err != nil {
		return nil, err
	}
	var tail json.RawMessage
	if err := dec.Decode(&tail); err != io.EOF {
		return nil, fmt.Errorf("trailing data")
	}
	if doc.Version != 1 {
		return nil, fmt.Errorf("unsupported version")
	}
	if doc.Cursor < 0 || doc.Cursor > len(doc.Tickets) {
		return nil, fmt.Errorf("invalid cursor")
	}
	l, err := New(doc.Initial)
	if err != nil {
		return nil, err
	}
	for i, t := range doc.Tickets {
		if err := l.Apply(t); err != nil {
			return nil, fmt.Errorf("ticket %d: %w", i, err)
		}
	}
	return l, nil
}
func (l *Ledger) Restore(data []byte) error {
	next, err := Load(bytes.NewReader(data))
	if err != nil {
		return err
	}
	*l = *next
	return nil
}
func (l *Ledger) Fork() *Ledger {
	log := l.History()
	return &Ledger{origin: copyRacks(l.origin), live: copyRacks(l.live), log: log, cursor: l.cursor}
}
