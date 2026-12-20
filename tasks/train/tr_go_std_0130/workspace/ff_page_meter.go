package ffpagemeter

import (
	"bufio"
	"io"
)

func PageWidths(src io.Reader) ([]int, error) {
	b := bufio.NewReader(src)
	var pages []int
	col, peak := 0, 0
	open := false
	for {
		r, _, err := b.ReadRune()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		open = true
		switch r {
		case '\f':
			pages = append(pages, peak)
			col = 0
			peak = 0
			open = false
		case '\n', '\r':
			col = 0
		case '\t':
			col = ((col + 7) / 8) * 8
		case '\b':
			col = max(0, col-1)
		default:
			col++
		}
		peak = max(peak, col)
	}
	if open {
		pages = append(pages, peak)
	}
	return pages, nil
}
