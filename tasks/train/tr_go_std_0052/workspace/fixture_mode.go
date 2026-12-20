package main

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"strconv"
	"strings"
	"testing/fstest"
)

type boardFiles struct {
	Files map[string]string
	At    string
	Key   string
}

func InspectExecutablePapers(disk fs.FS, at, key string) (string, error) {

	data, e := fs.ReadFile(disk, at)
	if e != nil {
		return "", e
	}
	var found []string
	for _, line := range strings.Split(string(data), "\n") {
		if line == "" {
			continue
		}
		mode, name, ok := strings.Cut(line, " ")
		if !ok || len(mode) != 3 || !fs.ValidPath(name) {
			return "", fmt.Errorf("invalid registry row")
		}
		v, e := strconv.ParseUint(mode, 8, 9)
		if e != nil {
			return "", e
		}
		st, e := fs.Stat(disk, name)
		if e != nil {
			return "", e
		}
		if st.Mode().IsRegular() && v&0010 != 0 {
			found = append(found, name)
		}
	}
	return strings.Join(found, "\n"), nil
}
func ExecutablePapers(input string) (string, error) {

	var test boardFiles
	if err := json.Unmarshal([]byte(input), &test); err != nil {
		return "", err
	}
	disk := fstest.MapFS{}
	for name, value := range test.Files {
		if !fs.ValidPath(name) || name == "." {
			return "", fmt.Errorf("invalid file name %q", name)
		}
		disk[name] = &fstest.MapFile{Data: []byte(value)}
	}
	return InspectExecutablePapers(disk, test.At, test.Key)
}
