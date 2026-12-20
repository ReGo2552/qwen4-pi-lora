package sgfmainline

import (
	"fmt"
	"strings"
)

type tree struct {
	nodes    [][]string
	children []*tree
}
type scannerSGF struct {
	src string
	i   int
}

func (s *scannerSGF) skip() {
	for s.i < len(s.src) && strings.ContainsRune(" \t\r\n", rune(s.src[s.i])) {
		s.i++
	}
}
func (s *scannerSGF) eats(c byte) bool {
	s.skip()
	if s.i < len(s.src) && s.src[s.i] == c {
		s.i++
		return true
	}
	return false
}
func (s *scannerSGF) value() (string, error) {
	var b strings.Builder
	for s.i < len(s.src) {
		c := s.src[s.i]
		s.i++
		switch c {
		case ']':
			return b.String(), nil
		case '\\':
			if s.i >= len(s.src) {
				return "", fmt.Errorf("dangling escape")
			}
			c = s.src[s.i]
			s.i++
			if c == '\n' {
				b.WriteByte(' ')
				continue
			}
		}
		b.WriteByte(c)
	}
	return "", fmt.Errorf("unterminated value")
}
func (s *scannerSGF) branch(depth int) (*tree, error) {
	if depth > 64 || !s.eats('(') {
		return nil, fmt.Errorf("tree opening")
	}
	t := new(tree)
	for s.eats(';') {
		var node []string
		for {
			s.skip()
			start := s.i
			for s.i < len(s.src) && s.src[s.i] >= 'A' && s.src[s.i] <= 'Z' {
				s.i++
			}
			if start == s.i {
				break
			}
			id := s.src[start:s.i]
			if !s.eats('[') {
				return nil, fmt.Errorf("missing value")
			}
			for {
				v, e := s.value()
				if e != nil {
					return nil, e
				}
				if id == "B" || id == "W" {
					if v != "" && (len(v) != 2 || strings.Trim(v, "abcdefghijklmnopqrstuvwxyz") != "") {
						return nil, fmt.Errorf("invalid move")
					}
					node = append(node, id+":"+v)
				}
				if !s.eats('[') {
					break
				}
			}
		}
		if len(node) > 1 {
			return nil, fmt.Errorf("multiple moves")
		}
		t.nodes = append(t.nodes, node)
	}
	if len(t.nodes) == 0 {
		return nil, fmt.Errorf("empty sequence")
	}
	for {
		s.skip()
		if s.i >= len(s.src) || s.src[s.i] != '(' {
			break
		}
		c, e := s.branch(depth + 1)
		if e != nil {
			return nil, e
		}
		t.children = append(t.children, c)
	}
	if !s.eats(')') {
		return nil, fmt.Errorf("tree closing")
	}
	return t, nil
}

func parseSgfMainline(raw string) (*tree, error) {

	s := scannerSGF{src: strings.ReplaceAll(raw, "\r\n", "\n")}
	t, e := s.branch(0)
	if e != nil {
		return nil, e
	}
	s.skip()
	if s.i != len(s.src) {
		return nil, fmt.Errorf("trailing data")
	}
	return t, nil

}
