package main

import (
	"bytes"
	"errors"
	"io"
)

func newRaster(w, h int) (*raster, error) {
	if w < 1 || w > 512 || h < 1 || h > 512 {
		return nil, errors.New("invalid canvas")
	}
	rows := make([][]int, h)
	for i := range rows {
		rows[i] = make([]int, w)
	}
	return &raster{rows: rows, width: w, height: h}, nil
}

func (r *raster) paint(values []byte) error {
	if r.y >= r.height || r.x+len(values) > r.width {
		return errors.New("run outside row")
	}
	for _, v := range values {
		r.rows[r.y][r.x] = int(v)
		r.x++
	}
	return nil
}

func literal(rd *bytes.Reader, n int) ([]byte, error) {
	row := make([]byte, n)
	if _, err := io.ReadFull(rd, row); err != nil {
		return nil, err
	}
	if n%2 == 0 {
		if _, err := rd.ReadByte(); err != nil {
			return nil, err
		}
	}
	return row, nil
}
