package main

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"testing/fstest"
)

type boardFiles struct {
	Files map[string]string
	At    string
	Key   string
}

func InspectMappedPosition(disk fs.FS, at, key string) (string, error) {

	b, e := fs.ReadFile(disk, at)
	if e != nil {
		return "", e
	}
	fset := token.NewFileSet()
	f, e := parser.ParseFile(fset, at, b, 0)
	if e != nil {
		return "", e
	}
	var pos token.Pos
	ast.Inspect(f, func(node ast.Node) bool {
		if pos.IsValid() {
			return false
		}
		if id, ok := node.(*ast.Ident); ok && id.Name == key {
			pos = id.Pos()
			return false
		}
		return true
	})
	if !pos.IsValid() {
		return "", fmt.Errorf("no such identifier")
	}
	p := fset.PositionFor(pos, false)
	return fmt.Sprintf("%d:%d", p.Line, p.Column), nil
}
func MappedPosition(input string) (string, error) {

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
	return InspectMappedPosition(disk, test.At, test.Key)
}
