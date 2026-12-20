package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"strings"
)

type bundleItem struct {
	Name, Text string
	Stored     bool
}

func BuildPosterBundle(w io.Writer, rows []bundleItem) error {
	archive := zip.NewWriter(w)
	seen := map[string]bool{}
	for _, item := range rows {
		if !fs.ValidPath(item.Name) || item.Name == "." || seen[item.Name] {
			return fmt.Errorf("invalid item %q", item.Name)
		}
		seen[item.Name] = true
		method := uint16(zip.Deflate)
		if item.Stored && len(item.Text) == 0 {
			method = zip.Store
		}
		h := &zip.FileHeader{Name: item.Name, Method: method}
		part, e := archive.CreateHeader(h)
		if e != nil {
			return e
		}
		if _, e = io.WriteString(part, item.Text); e != nil {
			return e
		}
	}
	return archive.Close()
}
func wireBundleMethods(raw string) ([]byte, error) { return []byte(raw), nil }
func ConvertBundleMethods(src io.Reader, dst io.Writer) error {

	var rows []bundleItem
	if e := json.NewDecoder(src).Decode(&rows); e != nil {
		return e
	}
	var ar bytes.Buffer
	if e := BuildPosterBundle(&ar, rows); e != nil {
		return e
	}
	reader, e := zip.NewReader(bytes.NewReader(ar.Bytes()), int64(ar.Len()))
	if e != nil {
		return e
	}
	var out []string
	for _, f := range reader.File {
		way := "deflate"
		if f.Method == zip.Store {
			way = "store"
		}
		out = append(out, fmt.Sprintf("%s:%s:%d", f.Name, way, f.UncompressedSize64))
	}
	_, e = io.WriteString(dst, strings.Join(out, "\n"))
	return e
}
func BundleMethods(input string) (string, error) {

	raw, err := wireBundleMethods(input)
	if err != nil {
		return "", err
	}
	var dst bytes.Buffer
	if err := ConvertBundleMethods(bytes.NewReader(raw), &dst); err != nil {
		return "", err
	}
	return dst.String(), nil
}
