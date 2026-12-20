package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
)

type Display struct {
	Color   bool   `json:"color"`
	Columns int    `json:"columns"`
	Title   string `json:"title"`
}

func ResolveDisplay(args []string, config io.Reader) (Display, error) {
	base := Display{true, 80, "Report"}
	d := json.NewDecoder(config)
	if e := d.Decode(&base); e != nil && e != io.EOF {
		return Display{}, e
	}
	var extra any
	if e := d.Decode(&extra); e != io.EOF {
		return Display{}, fmt.Errorf("unexpected config data")
	}
	f := flag.NewFlagSet("display", flag.ContinueOnError)
	f.SetOutput(io.Discard)
	color := f.Bool("color", false, "use color")
	cols := f.Int("columns", 0, "output width")
	title := f.String("title", "", "report title")
	if e := f.Parse(args); e != nil {
		return Display{}, e
	}
	if f.NArg() != 0 {
		return Display{}, fmt.Errorf("unexpected argument")
	}
	if *color {
		base.Color = true
	}
	if *cols != 0 {
		base.Columns = *cols
	}
	if *title != "" {
		base.Title = *title
	}
	if base.Columns < 0 || base.Columns > 240 {
		return Display{}, fmt.Errorf("invalid columns")
	}
	return base, nil
}
