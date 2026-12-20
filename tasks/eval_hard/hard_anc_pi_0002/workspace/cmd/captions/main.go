package main

import (
	"encoding/json"
	c "example.local/hard_anc_pi_0002"
	"flag"
	"fmt"
	"io"
	"os"
)

func run(args []string, in io.Reader, out io.Writer) error {
	f := flag.NewFlagSet("caption-project", flag.ContinueOnError)
	op := f.String("op", "render", "render, vtt, inspect, source, output, boundary, parts, active, chapters, speakers, normalize")
	at := f.Int("at", 0, "frame")
	end := f.Int("end", 0, "exclusive end")
	side := f.String("side", "right", "boundary side")
	if err := f.Parse(args); err != nil {
		return err
	}
	p, err := c.Read(in)
	if err != nil {
		return err
	}
	m, err := c.NewMap(p.Track.Length, p.Cuts)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(out)
	coord := func(v int, ok bool) error {
		if !ok {
			return enc.Encode(nil)
		}
		return enc.Encode(v)
	}
	switch *op {
	case "source":
		return coord(m.AtSource(*at))
	case "output":
		return coord(m.AtOutput(*at))
	case "boundary":
		return coord(m.Boundary(*at, *side))
	case "inspect":
		return enc.Encode(m.Pieces())
	case "parts":
		ps, err := m.Parts(c.Span{Start: *at, End: *end})
		if err != nil {
			return err
		}
		return enc.Encode(ps)
	case "normalize":
		p.Cuts = m.Cuts()
		return p.Write(out)
	}
	r, err := p.Render()
	if err != nil {
		return err
	}
	switch *op {
	case "render":
		return enc.Encode(r)
	case "vtt":
		return c.WriteVTT(out, r, p.Rate)
	case "coverage":
		q, err := r.Coverage(c.Span{Start: *at, End: *end})
		if err != nil {
			return err
		}
		return enc.Encode(q)
	case "active":
		return enc.Encode(r.Active(*at))
	case "chapters":
		v, ok := r.ChapterAt(*at)
		if !ok {
			return enc.Encode(nil)
		}
		return enc.Encode(v)
	case "speakers":
		return enc.Encode(r.SpeakerFrames())
	default:
		return fmt.Errorf("unknown operation %q", *op)
	}
}
func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
