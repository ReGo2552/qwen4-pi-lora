package captions

import (
	"fmt"
	"sort"
)

type Piece struct {
	Source Span `json:"source"`
	Output Span `json:"output"`
}
type EditMap struct {
	length   int
	cuts     []Span
	pieces   []Piece
	duration int
}

func NewMap(length int, cuts []Span) (*EditMap, error) {
	norm, err := Coalesce(cuts, length)
	if err != nil {
		return nil, err
	}
	out := &EditMap{length: length, cuts: norm, pieces: []Piece{}}
	for _, s := range Complement(norm, length) {
		p := Span{out.duration, out.duration + s.Len()}
		out.pieces = append(out.pieces, Piece{s, p})
		out.duration = p.End
	}
	return out, nil
}
func (m *EditMap) Original() int   { return m.length }
func (m *EditMap) Duration() int   { return m.duration }
func (m *EditMap) Cuts() []Span    { return append([]Span{}, m.cuts...) }
func (m *EditMap) Pieces() []Piece { return append([]Piece{}, m.pieces...) }
func (m *EditMap) AtSource(t int) (int, bool) {
	i := sort.Search(len(m.pieces), func(i int) bool { return m.pieces[i].Source.End > t })
	if i == len(m.pieces) {
		return 0, false
	}
	p := m.pieces[i]
	if !p.Source.Contains(t) {
		return 0, false
	}
	return p.Output.Start + t - p.Source.Start, true
}
func (m *EditMap) AtOutput(t int) (int, bool) {
	i := sort.Search(len(m.pieces), func(i int) bool { return m.pieces[i].Output.End > t })
	if i == len(m.pieces) {
		return 0, false
	}
	p := m.pieces[i]
	if !p.Output.Contains(t) {
		return 0, false
	}
	return p.Source.Start + t - p.Output.Start, true
}
func (m *EditMap) Boundary(t int, side string) (int, bool) {
	if t < 0 || t > m.duration || (side != "left" && side != "right") {
		return 0, false
	}
	if side == "left" {
		return m.AtOutput(t)
	}
	return m.AtOutput(t)
}
func (m *EditMap) Parts(s Span) ([]Piece, error) {
	if !s.Valid(m.length) {
		return nil, fmt.Errorf("outside source: %s", s)
	}
	out := []Piece{}
	for _, p := range m.pieces {
		hit, ok := s.Intersect(p.Source)
		if !ok {
			continue
		}
		out = append(out, Piece{hit, hit.Shift(-m.length + m.duration)})
	}
	return out, nil
}
func (m *EditMap) InverseParts(s Span) ([]Piece, error) {
	if !s.Valid(m.duration) {
		return nil, fmt.Errorf("outside output: %s", s)
	}
	out := []Piece{}
	for _, p := range m.pieces {
		hit, ok := s.Intersect(p.Output)
		if !ok {
			continue
		}
		out = append(out, Piece{hit.Shift(p.Source.Start - p.Output.Start), hit})
	}
	return out, nil
}
