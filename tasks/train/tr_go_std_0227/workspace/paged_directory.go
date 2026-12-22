package pageddirectory

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"strings"
	"testing/fstest"
)

func DirectoryPages(root fs.FS, name string, n int) (string, error) {
	f, e := root.Open(name)
	if e != nil {
		return "", e
	}
	defer f.Close()
	dir, ok := f.(fs.ReadDirFile)
	if !ok {
		return "", fmt.Errorf("%q is not a directory", name)
	}
	var pages []string
	for {
		ents, e := dir.ReadDir(n)
		if e != nil && e != io.EOF {
			return "", e
		}
		var names []string
		for _, d := range ents {
			names = append(names, d.Name())
		}
		if len(ents) == n {
			pages = append(pages, strings.Join(names, ","))
		}
		if e == io.EOF {
			break
		}
	}
	return strings.Join(pages, "/"), nil
}

// PagedDirectory is the entry point used by the local smoke tests.
func PagedDirectory(raw string) (string, error) {

	var v struct {
		Files []string
		Dir   string
		Page  int
	}
	if e := json.Unmarshal([]byte(raw), &v); e != nil {
		return "", e
	}
	if v.Page < 1 || v.Page > 64 || !fs.ValidPath(v.Dir) {
		return "", fmt.Errorf("bad directory request")
	}
	m := fstest.MapFS{}
	for _, p := range v.Files {
		if !fs.ValidPath(p) || p == "." {
			return "", fmt.Errorf("bad file path")
		}
		m[p] = &fstest.MapFile{Data: []byte("card")}
	}
	return DirectoryPages(m, v.Dir, v.Page)
}
