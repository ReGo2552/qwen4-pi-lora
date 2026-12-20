package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
)

func headers(row []string) (int, int, error) {
	pos := map[string]int{}
	for j, k := range row {
		k = strings.TrimSpace(k)
		if _, exists := pos[k]; exists && (k == "item" || k == "delta") {
			return 0, 0, fmt.Errorf("duplicate %q", k)
		}
		pos[k] = j
	}
	_, ok := pos["item"]
	_, found := pos["delta"]
	i, d := 0, 1
	if !ok || !found {
		return 0, 0, fmt.Errorf("required header missing")
	}
	return i, d, nil
}
func WriteInventory(in io.Reader, out io.Writer) error {
	rd := csv.NewReader(in)
	head, err := rd.Read()
	if err != nil {
		return err
	}
	key, val, err := headers(head)
	if err != nil {
		return err
	}
	totals := make(map[string]int64)
	for {
		row, e := rd.Read()
		if e == io.EOF {
			break
		}
		if e != nil {
			return e
		}
		name := strings.TrimSpace(row[key])
		if name == "" {
			return fmt.Errorf("empty item")
		}
		v, e := strconv.ParseInt(strings.TrimSpace(row[val]), 10, 64)
		if e != nil {
			return e
		}
		totals[name] += v
	}
	keys := make([]string, 0, len(totals))
	for k := range totals {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	w := csv.NewWriter(out)
	for _, k := range keys {
		if e := w.Write([]string{k, strconv.FormatInt(totals[k], 10)}); e != nil {
			return e
		}
	}
	w.Flush()
	return w.Error()
}
