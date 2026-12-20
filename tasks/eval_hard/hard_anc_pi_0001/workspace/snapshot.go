package archive

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
)

type snapshot struct {
	Version int     `json:"version"`
	Entries []Entry `json:"entries"`
	Links   []Link  `json:"links"`
}
type legacyEntry struct {
	Number string   `json:"number"`
	Title  string   `json:"title"`
	Year   int      `json:"year"`
	Tags   []string `json:"tags"`
}
type legacyLink struct {
	From string `json:"from"`
	To   string `json:"to"`
	Kind string `json:"kind"`
}
type legacySnapshot struct {
	Version int           `json:"version"`
	Entries []legacyEntry `json:"entries"`
	Links   []legacyLink  `json:"links"`
}

func decode(data []byte, dst any) error {
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if err := d.Decode(dst); err != nil {
		return err
	}
	var extra any
	if err := d.Decode(&extra); err != io.EOF {
		return fmt.Errorf("expected one document")
	}
	return nil
}
func (c *Catalog) Export() ([]byte, error) {
	return json.Marshal(snapshot{Version: 2, Entries: c.Entries(), Links: c.Links()})
}
func (c *Catalog) Import(data []byte) error {
	var head struct {
		Version int `json:"version"`
	}
	if err := json.Unmarshal(data, &head); err != nil {
		return err
	}
	next := New()
	var entries []Entry
	var links []Link
	switch head.Version {
	case 1:
		var old legacySnapshot
		if err := decode(data, &old); err != nil {
			return err
		}
		for _, v := range old.Entries {
			entries = append(entries, Entry{Ref: Ref{"main", v.Number}, Title: v.Title, Year: v.Year, Tags: v.Tags})
		}
		for _, l := range old.Links {
			links = append(links, Link{From: Ref{"main", l.From}, To: Ref{"main", l.To}, Kind: l.Kind})
		}
	case 2:
		var doc snapshot
		if err := decode(data, &doc); err != nil {
			return err
		}
		entries = doc.Entries
		links = doc.Links
		for i := range entries {
			entries[i].Ref.Shelf = "main"
		}
	default:
		return fmt.Errorf("unsupported version %d", head.Version)
	}
	for i, v := range entries {
		if err := next.Insert(v); err != nil {
			return fmt.Errorf("entry %d: %w", i, err)
		}
	}
	for i, l := range links {
		if err := next.Relate(l); err != nil {
			return fmt.Errorf("link %d: %w", i, err)
		}
	}
	*c = *next
	return nil
}
