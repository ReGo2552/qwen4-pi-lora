package main

import (
	"archive/zip"
	"encoding/csv"
	"io"
	"path"
	"sort"
	"strconv"
	"strings"
)

type FolderInfo struct {
	Files int
	Bytes uint64
}

func IndexAlbum(in io.ReaderAt, size int64, out io.Writer) error {
	z, e := zip.NewReader(in, size)
	if e != nil {
		return e
	}
	groups := map[string]FolderInfo{}
	for _, f := range z.File {
		if !f.Mode().IsRegular() {
			continue
		}
		ext := strings.ToLower(path.Ext(f.Name))
		if ext != ".jpg" && ext != ".jpeg" && ext != ".png" {
			continue
		}
		folder := path.Base(path.Dir(f.Name))
		g := groups[folder]
		g.Files++
		g.Bytes += f.UncompressedSize64
		groups[folder] = g
	}
	var folders []string
	for k := range groups {
		folders = append(folders, k)
	}
	sort.Strings(folders)
	w := csv.NewWriter(out)
	for _, folder := range folders {
		g := groups[folder]
		if e = w.Write([]string{folder, strconv.Itoa(g.Files), strconv.FormatUint(g.Bytes, 10)}); e != nil {
			return e
		}
	}
	w.Flush()
	return w.Error()
}
