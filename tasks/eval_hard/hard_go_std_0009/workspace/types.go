package main

import (
	"errors"
	"strings"
)

type Tile struct {
	ID     string
	Rows   []string
	Rotate bool
}
type Input struct {
	Board []string
	Tiles []Tile
}
type Placement struct {
	ID                        string
	Page, X, Y, Turn, Contact int
}
type Output = []Placement
type point struct{ x, y int }
type shape struct {
	w, h   int
	points []point
}

func readMask(rows []string) (shape, error) {
	if len(rows) == 0 || len(rows) > 64 || len(rows[0]) == 0 || len(rows[0]) > 64 {
		return shape{}, errors.New("invalid mask size")
	}
	out := shape{w: len(rows[0]), h: len(rows)}
	for y, row := range rows {
		if len(row) != out.w || strings.Trim(row, ".#") != "" {
			return shape{}, errors.New("invalid mask row")
		}
		for x, b := range row {
			if b == '#' {
				out.points = append(out.points, point{x, y})
			}
		}
	}
	return out, nil
}
func quarter(s shape) shape {
	out := shape{w: s.h, h: s.w}
	for _, p := range s.points {
		out.points = append(out.points, point{p.y, s.w - 1 - p.x})
	}
	return out
}
