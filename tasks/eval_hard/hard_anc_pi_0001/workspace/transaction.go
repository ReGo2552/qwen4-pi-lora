package archive

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
)

type Change struct {
	Op    string `json:"op"`
	Entry Entry  `json:"entry,omitempty"`
	From  Ref    `json:"from,omitempty"`
	To    Ref    `json:"to,omitempty"`
	Kind  string `json:"kind,omitempty"`
}

func (c *Catalog) apply(x Change) error {
	switch x.Op {
	case "insert":
		return c.Insert(x.Entry)
	case "update":
		return c.Update(x.Entry)
	case "remove":
		return c.Remove(x.From)
	case "refile":
		return c.Refile(x.From, x.To)
	case "relate":
		return c.Relate(Link{x.From, x.To, x.Kind})
	case "unrelate":
		return c.Unrelate(Link{x.From, x.To, x.Kind})
	default:
		return fmt.Errorf("unknown operation %q", x.Op)
	}
}
func (c *Catalog) Batch(xs []Change) error {
	next := c
	for i, x := range xs {
		if err := next.apply(x); err != nil {
			return fmt.Errorf("change %d (%s): %w", i, x.Op, err)
		}
	}
	*c = *next
	return nil
}
func (c *Catalog) ApplyStream(r io.Reader) error {
	d := json.NewDecoder(r)
	d.DisallowUnknownFields()
	var xs []Change
	for {
		var x Change
		err := d.Decode(&x)
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("change %d: %w", len(xs), err)
		}
		xs = append(xs, x)
	}
	return c.Batch(xs)
}
func (c *Catalog) Preview(xs []Change) ([]byte, error) {
	next := c.Clone()
	if err := next.Batch(xs); err != nil {
		return nil, err
	}
	return next.Export()
}
func (c *Catalog) Same(other *Catalog) bool {
	a, err := c.Export()
	if err != nil {
		return false
	}
	b, err := other.Export()
	return err == nil && bytes.Equal(a, b)
}
