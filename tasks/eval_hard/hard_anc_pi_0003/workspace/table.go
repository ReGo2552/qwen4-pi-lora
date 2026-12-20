package racks

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"
)

func ReadLegs(r io.Reader) ([]Leg, error) {
	cr := csv.NewReader(r)
	header, err := cr.Read()
	if err != nil {
		return nil, fmt.Errorf("header: %w", err)
	}
	cols := map[string]int{}
	for i, h := range header {
		key := strings.TrimSpace(h)
		if _, exists := cols[key]; exists {
			return nil, fmt.Errorf("duplicate column %q", key)
		}
		cols[key] = i
	}
	for _, k := range []string{"from", "to", "item", "units"} {
		if _, ok := cols[k]; !ok {
			return nil, fmt.Errorf("missing column %q", k)
		}
	}
	out := []Leg{}
	for row := 2; ; row++ {
		fields, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("row %d: %w", row, err)
		}
		n, err := strconv.Atoi(fields[cols["units"]])
		if err != nil {
			return nil, fmt.Errorf("row %d: %w", row, err)
		}
		x := Leg{fields[cols["from"]], fields[cols["to"]], fields[cols["item"]], n}
		out = append(out, x)
	}
	return out, nil
}
func WriteLegs(w io.Writer, xs []Leg) error {
	cw := csv.NewWriter(w)
	if err := cw.Write([]string{"from", "to", "item", "units"}); err != nil {
		return err
	}
	for _, x := range xs {
		if err := cw.Write([]string{x.From, x.To, x.Item, strconv.Itoa(x.Units)}); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}
