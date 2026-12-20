package main

import (
	"io/fs"
	"path"
	"sort"
	"strings"
)

func relDir(start, name string) string {
	if name == start {
		return "."
	}
	if start == "." {
		return name
	}
	return strings.TrimPrefix(name, start+"/")
}
func DiscoverExhibits(fsys fs.FS, start string) ([]string, error) {
	if !fs.ValidPath(start) {
		return nil, fs.ErrInvalid
	}
	if start != "." {
		at := "."
		for _, part := range strings.Split(start, "/") {
			entries, e := fs.ReadDir(fsys, at)
			if e != nil {
				return nil, e
			}
			exists := false
			for _, en := range entries {
				if en.Name() == part {
					if !en.IsDir() {
						return nil, &fs.PathError{Op: "walk", Path: start, Err: fs.ErrInvalid}
					}
					exists = true
					break
				}
			}
			if !exists {
				return nil, &fs.PathError{Op: "walk", Path: start, Err: fs.ErrNotExist}
			}
			at = path.Join(at, part)
		}
	}
	var found []string
	e := fs.WalkDir(fsys, start, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			entries, e := fs.ReadDir(fsys, p)
			if e != nil {
				return e
			}
			for _, en := range entries {
				if en.Name() == ".nolist" && en.Type().IsRegular() {
					return nil
				}
			}
			return nil
		}
		if d.Type().IsRegular() && d.Name() == "exhibit.json" {
			found = append(found, relDir(start, path.Dir(p)))
		}
		return nil
	})
	if e != nil {
		return nil, e
	}
	sort.Strings(found)
	return found, nil
}
