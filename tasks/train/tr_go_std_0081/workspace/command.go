package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
)

// With -list, convert an ordered JSON list atomically rather than writing partial answers.
func runMessageEntries(args []string, src io.Reader, dst io.Writer) error {
	data, err := io.ReadAll(src)
	if err != nil {
		return err
	}
	if len(args) == 0 {
		s, err := MessageEntries(string(data))
		if err != nil {
			return err
		}
		_, err = io.WriteString(dst, s)
		return err
	}
	if len(args) != 1 || args[0] != "-list" {
		return fmt.Errorf("usage: po_linejoin [-list]")
	}
	var values []string
	if err := json.Unmarshal(data, &values); err != nil {
		return fmt.Errorf("input list: %w", err)
	}
	results := make([]string, 0, len(values))
	for i, s := range values {
		v, err := MessageEntries(s)
		if err != nil {
			return fmt.Errorf("item %d: %w", i+1, err)
		}
		results = append(results, v)
	}
	var staged bytes.Buffer
	if err := json.NewEncoder(&staged).Encode(results); err != nil {
		return err
	}
	_, err = staged.WriteTo(dst)
	return err
}
func main() {
	if err := runMessageEntries(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
