package main

import (
	"encoding/csv"
	"io"
)

func loadSheet(in io.Reader) ([][]string, int, error) {
	r := csv.NewReader(in)
	r.FieldsPerRecord = -1
	var rows [][]string
	width := 0
	for {
		row, e := r.Read()
		if e == io.EOF {
			break
		}
		if e != nil {
			return nil, 0, e
		}
		if len(rows) == 0 {
			width = len(row)
		}
		rows = append(rows, row)
	}
	return rows, width, nil
}
func WriteSheet(in io.Reader, out io.Writer) error {
	rows, width, e := loadSheet(in)
	if e != nil {
		return e
	}
	w := csv.NewWriter(out)
	for col := 0; col < width; col++ {
		line := make([]string, len(rows))
		for ri, row := range rows {
			if col < len(row) {
				line[ri] = row[col]
			}
		}
		if e = w.Write(line); e != nil {
			return e
		}
	}
	w.Flush()
	return w.Error()
}
