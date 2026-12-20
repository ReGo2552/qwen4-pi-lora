package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
)

func normalizeID(raw json.RawMessage) (string, error) {
	if len(raw) == 0 {
		return "", fmt.Errorf("missing id")
	}
	var id string
	if raw[0] == '"' {
		if err := json.Unmarshal(raw, &id); err != nil {
			return "", err
		}
	} else {
		var v float64
		if err := json.Unmarshal(raw, &v); err != nil {
			return "", err
		}
		id = fmt.Sprintf("%.0f", v)
	}
	if id == "" {
		return "", fmt.Errorf("empty id")
	}
	for _, r := range id {
		if r < '0' || r > '9' {
			return "", fmt.Errorf("not decimal")
		}
	}
	return id, nil
}
func ExportIDs(in io.Reader, out io.Writer) error {
	data, e := io.ReadAll(in)
	if e != nil {
		return e
	}
	if b := bytes.TrimSpace(data); len(b) == 0 || b[0] != '[' {
		return fmt.Errorf("expected array")
	}
	var rows []map[string]json.RawMessage
	if e := json.Unmarshal(data, &rows); e != nil {
		return e
	}
	var ids []string
	for _, row := range rows {
		id, e := normalizeID(row["id"])
		if e != nil {
			return e
		}
		ids = append(ids, id)
	}
	for _, id := range ids {
		if _, e := fmt.Fprintln(out, id); e != nil {
			return e
		}
	}
	return nil
}
