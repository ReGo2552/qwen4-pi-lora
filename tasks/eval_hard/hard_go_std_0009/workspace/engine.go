package main

import (
	"errors"
	"fmt"
)

func place(tiles []Tile, board shape) ([]Placement, error) {
	blocked := map[point]bool{}
	for _, p := range board.points {
		blocked[p] = true
	}
	pages := []page{}
	names := map[string]bool{}
	out := []Placement{}
	for _, tile := range tiles {
		if tile.ID == "" || names[tile.ID] {
			return nil, errors.New("missing or duplicate tile")
		}
		names[tile.ID] = true
		base, e := readMask(tile.Rows)
		if e != nil || len(base.points) == 0 {
			return nil, errors.New("empty or invalid tile")
		}
		shapes := []shape{base}
		if tile.Rotate {
			shapes = append(shapes, quarter(base))
		}
		best := Placement{Contact: -1}
		search := func(pageID int, p page) {
			for y := 0; y < board.h; y++ {
				for x := 0; x < board.w; x++ {
					for rot, form := range shapes {
						score, ok := evaluate(p, board, blocked, form, x, y)
						if ok && best.Contact < 0 {
							best = Placement{tile.ID, pageID, x, y, rot, score}
						}
					}
				}
			}
		}
		for j, p := range pages {
			search(j, p)
		}
		if best.Contact < 0 {
			p := page{map[point]bool{}}
			search(len(pages), p)
			if best.Contact < 0 {
				return nil, fmt.Errorf("tile does not fit %s", tile.ID)
			}
			pages = append(pages, p)
		}
		for _, q := range shapes[best.Turn].points {
			pages[best.Page].slots[point{best.X + q.x, best.Y + q.y}] = true
		}
		out = append(out, best)
	}
	return out, nil
}
func Solve(in Input) (Output, error) {
	board, e := readMask(in.Board)
	if e != nil {
		return nil, e
	}
	return place(in.Tiles, board)
}
