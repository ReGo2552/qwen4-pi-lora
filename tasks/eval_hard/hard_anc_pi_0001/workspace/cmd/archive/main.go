package main

import (
	"bytes"
	"encoding/json"
	lib "example.local/hard_anc_pi_0001"
	"flag"
	"fmt"
	"io"
	"os"
)

func run(args []string, in io.Reader, out io.Writer) error {
	f := flag.NewFlagSet("archive", flag.ContinueOnError)
	op := f.String("op", "export", "export, csv, summary, refile, reach, batch")
	shelf := f.String("shelf", "main", "shelf name")
	number := f.String("number", "", "entry number")
	toShelf := f.String("to-shelf", "", "destination shelf")
	toNumber := f.String("to-number", "", "destination number")
	kind := f.String("kind", "", "relation filter")
	depth := f.Int("depth", 1, "maximum hops")
	tag := f.String("tag", "", "tag filter")
	text := f.String("text", "", "title substring")
	changes := f.String("changes", "", "NDJSON change file")
	if err := f.Parse(args); err != nil {
		return err
	}
	buf, err := io.ReadAll(in)
	if err != nil {
		return err
	}
	c := lib.New()
	if len(bytes.TrimSpace(buf)) > 0 {
		if err = c.Import(buf); err != nil {
			return err
		}
	}
	r := lib.Ref{Shelf: *shelf, Number: *number}
	switch *op {
	case "export":
	case "csv":
		return c.WriteCSV(out, lib.Filter{Shelf: *shelf, Tag: *tag, Text: *text})
	case "summary":
		return json.NewEncoder(out).Encode(c.Summaries())
	case "refile":
		if err := c.Refile(r, lib.Ref{Shelf: *toShelf, Number: *toNumber}); err != nil {
			return err
		}
	case "reach":
		xs, err := c.Reach(r, *kind, *depth)
		if err != nil {
			return err
		}
		return json.NewEncoder(out).Encode(xs)
	case "batch":
		h, err := os.Open(*changes)
		if err != nil {
			return err
		}
		defer h.Close()
		if err := c.ApplyStream(h); err != nil {
			return err
		}
	default:
		return fmt.Errorf("unknown operation %q", *op)
	}
	data, err := c.Export()
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, string(data))
	return err
}
func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
