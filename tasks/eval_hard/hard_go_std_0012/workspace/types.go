package main

import (
	"errors"
	"strings"
	"unicode"
)

type Doc struct {
	ID   string
	Tags []string
}
type Input struct {
	Docs    []Doc
	Named   map[string]string
	Queries []string
}
type Output = [][]string
type parser struct {
	t  []string
	at int
}

func validName(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-' || r == '_') {
			return false
		}
	}
	return true
}
func tokenize(s string) ([]string, error) {
	var tokens []string
	var word strings.Builder
	flush := func() {
		if word.Len() != 0 {
			tokens = append(tokens, word.String())
			word.Reset()
		}
	}
	for _, r := range s {
		if unicode.IsSpace(r) {
			flush()
			continue
		}
		if strings.ContainsRune("()!&\\|*", r) {
			flush()
			tokens = append(tokens, string(r))
			continue
		}
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || strings.ContainsRune("@:_-", r)) {
			return nil, errors.New("bad token")
		}
		word.WriteRune(r)
	}
	flush()
	return tokens, nil
}
func (p *parser) match(s string) bool {
	if p.at < len(p.t) && p.t[p.at] == s {
		p.at++
		return true
	}
	return false
}
