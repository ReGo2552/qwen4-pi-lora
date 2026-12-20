package main

import (
	"encoding/json"
	"fmt"
	"io"
	"text/template"
)

type badgeInput struct {
	Format string
	Rows   []map[string]any
}

func pick(row map[string]any, key string, fallback any) any {
	if v, ok := row[key]; ok && v != nil && v != false && v != "" && v != json.Number("0") {
		return v
	}
	return fallback
}
func RenderBadges(in io.Reader, out io.Writer) error {
	dec := json.NewDecoder(in)
	dec.UseNumber()
	var input badgeInput
	if e := dec.Decode(&input); e != nil {
		return e
	}
	t, e := template.New("badge").Funcs(template.FuncMap{"pick": pick}).Parse(input.Format)
	if e != nil {
		return e
	}
	for _, r := range input.Rows {
		if e = t.Execute(out, r); e != nil {
			return e
		}
		if _, e = fmt.Fprintln(out); e != nil {
			return e
		}
	}
	return nil
}
