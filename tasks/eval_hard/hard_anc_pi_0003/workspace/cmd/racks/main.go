package main

import (
	"encoding/json"
	lib "example.local/hard_anc_pi_0003"
	"flag"
	"fmt"
	"io"
	"os"
)

func run(args []string, in io.Reader, out io.Writer) error {
	f := flag.NewFlagSet("racks", flag.ContinueOnError)
	op := f.String("op", "list", "list, save, apply, preview, redo, undo, seek, diff, related, totals, summary, csv")
	file := f.String("legs", "", "CSV path")
	id := f.String("id", "", "ticket ID")
	rack := f.String("rack", "", "rack filter")
	item := f.String("item", "", "item filter")
	n := f.Int("cursor", 0, "history cursor")
	if err := f.Parse(args); err != nil {
		return err
	}
	l, err := lib.Load(in)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(out)
	switch *op {
	case "list":
		return enc.Encode(l.Lines())
	case "summary":
		return enc.Encode(l.Summaries())
	case "totals":
		return enc.Encode(l.Totals())
	case "csv":
		return l.CSV(out)
	case "related":
		return enc.Encode(l.Related(*rack, *item))
	case "diff":
		v, err := l.Since(*n)
		if err != nil {
			return err
		}
		return enc.Encode(v)
	case "apply", "preview":
		h, err := os.Open(*file)
		if err != nil {
			return err
		}
		defer h.Close()
		xs, err := lib.ReadLegs(h)
		if err != nil {
			return err
		}
		t := lib.Ticket{ID: *id, Legs: xs}
		if *op == "preview" {
			res, err := l.Preview(t)
			if err != nil {
				return err
			}
			return enc.Encode(res)
		}
		if err := l.Apply(t); err != nil {
			return err
		}
	case "redo":
		if _, err := l.Redo(); err != nil {
			return err
		}
	case "undo":
		if _, err := l.Undo(); err != nil {
			return err
		}
	case "seek":
		if err := l.Seek(*n); err != nil {
			return err
		}
	case "save":
	default:
		return fmt.Errorf("unknown operation %q", *op)
	}
	return l.Save(out)
}
func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
