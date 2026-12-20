package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
)

type Event struct {
	ID     string
	Rev    int
	Status string
}

func readEvent(line string) (Event, error) {
	var e Event
	if err := json.Unmarshal([]byte(line), &e); err != nil {
		return e, err
	}
	if e.ID == "" || e.Rev < 1 || (e.Status != "open" && e.Status != "closed") {
		return e, fmt.Errorf("bad event")
	}
	return e, nil
}
func SummarizeLedger(in io.Reader, out io.Writer) error {
	latest := map[string]Event{}
	sc := bufio.NewScanner(in)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		e, err := readEvent(line)
		if err != nil {
			return err
		}
		latest[e.ID] = e
	}
	if err := sc.Err(); err != nil {
		return err
	}
	var ids []string
	for _, e := range latest {
		if e.Status == "open" {
			ids = append(ids, e.ID)
		}
	}
	sort.Strings(ids)
	for _, id := range ids {
		if _, e := fmt.Fprintln(out, id); e != nil {
			return e
		}
	}
	return nil
}
