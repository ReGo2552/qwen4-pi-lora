package captions

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

type ProjectFile struct {
	Version int    `json:"version"`
	Track   Track  `json:"track"`
	Cuts    []Span `json:"cuts"`
	Rate    Rate   `json:"rate"`
}

func Read(r io.Reader) (ProjectFile, error) {
	d := json.NewDecoder(r)
	d.DisallowUnknownFields()
	var p ProjectFile
	if err := d.Decode(&p); err != nil {
		return ProjectFile{}, err
	}
	var tail any
	if err := d.Decode(&tail); err != io.EOF {
		return ProjectFile{}, fmt.Errorf("trailing data")
	}
	if err := p.Validate(); err != nil {
		return ProjectFile{}, err
	}
	return p, nil
}
func (p ProjectFile) Validate() error {
	if p.Version != 1 {
		return fmt.Errorf("unsupported project version")
	}
	if !p.Rate.Valid() {
		return fmt.Errorf("invalid rate")
	}
	if err := p.Track.Validate(); err != nil {
		return err
	}
	_, err := NewMap(p.Track.Length, p.Cuts)
	return err
}
func (p ProjectFile) Render() (Render, error) {
	if err := p.Validate(); err != nil {
		return Render{}, err
	}
	m, err := NewMap(p.Track.Length, p.Cuts)
	if err != nil {
		return Render{}, err
	}
	return Project(p.Track, m)
}
func (p ProjectFile) Write(w io.Writer) error {
	if err := p.Validate(); err != nil {
		return err
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(p)
}
func WriteVTT(w io.Writer, r Render, rate Rate) error {
	if !rate.Valid() {
		return fmt.Errorf("invalid rate")
	}
	b := bufio.NewWriter(w)
	if _, err := fmt.Fprint(b, "WEBVTT\n\n"); err != nil {
		return err
	}
	for _, c := range r.Captions {
		a, err := rate.Stamp(c.Window.Start)
		if err != nil {
			return err
		}
		z, err := rate.Stamp(c.Window.End - 1)
		if err != nil {
			return err
		}
		text := strings.ReplaceAll(c.Text, "\r\n", "\n")
		if _, err := fmt.Fprintf(b, "%s.%d\n%s --> %s\n%s\n\n", c.ID, c.Part, a, z, text); err != nil {
			return err
		}
	}
	return b.Flush()
}
func (r Render) SpeakerFrames() map[string]int {
	res := map[string]int{}
	for _, c := range r.Captions {
		res[c.Speaker] += c.Window.Len()
	}
	return res
}
