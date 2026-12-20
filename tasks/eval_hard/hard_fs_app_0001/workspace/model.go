package main

import (
	"fmt"
	"strconv"
)

type clip struct {
	ID, Source string
	Lo, Hi     int
}
type model struct{ Clips []clip }

func seed() model { return model{[]clip{{"A", "A", 0, 8}, {"B", "B", 0, 5}, {"C", "C", 0, 7}}} }
func pos(cs []clip, id string) int {
	for i, c := range cs {
		if c.ID == id {
			return i
		}
	}
	return -1
}
func rows(s model) []string {
	r := []string{}
	at := 0
	for _, c := range s.Clips {
		r = append(r, fmt.Sprintf("%s src=%s[%d,%d) @%d", c.ID, c.Source, c.Lo, c.Hi, at))
		at += c.Hi - c.Lo
	}
	return r
}
func apply(s *model, p []string) bool {
	if len(p) < 3 {
		return false
	}
	i := pos(s.Clips, p[1])
	if i < 0 {
		return false
	}
	c := s.Clips[i]
	length := c.Hi - c.Lo
	switch p[0] {
	case "cut":
		if len(p) != 4 || pos(s.Clips, p[3]) >= 0 {
			return false
		}
		k, e := strconv.Atoi(p[2])
		if e != nil || k <= 0 || k >= length {
			return false
		}
		right := clip{p[3], c.ID, k, c.Hi}
		s.Clips[i].Hi = c.Lo + k
		s.Clips = append(s.Clips, clip{})
		copy(s.Clips[i+2:], s.Clips[i+1:])
		s.Clips[i+1] = right
	case "trim":
		if len(p) != 4 {
			return false
		}
		lo, e := strconv.Atoi(p[2])
		hi, f := strconv.Atoi(p[3])
		if e != nil || f != nil || lo < 0 || lo >= hi || hi > length {
			return false
		}
		s.Clips[i].Lo = c.Lo + lo
		s.Clips[i].Hi = hi
	case "before":
		if len(p) != 3 || p[1] == p[2] || pos(s.Clips, p[2]) < 0 {
			return false
		}
		s.Clips = append(s.Clips[:i], s.Clips[i+1:]...)
		j := pos(s.Clips, p[2])
		s.Clips = append(s.Clips, clip{})
		copy(s.Clips[j+1:], s.Clips[j:])
		s.Clips[j] = c
	default:
		return false
	}
	return true
}
