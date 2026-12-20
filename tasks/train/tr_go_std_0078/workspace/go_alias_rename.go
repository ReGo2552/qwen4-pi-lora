package main

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"strings"
)

func wireTypeAliasIndex(raw string) ([]byte, error) { return []byte(raw), nil }
func ConvertTypeAliasIndex(src io.Reader, dst io.Writer) error {

	srcFile, e := io.ReadAll(src)
	if e != nil {
		return e
	}
	f, e := parser.ParseFile(token.NewFileSet(), "model.go", srcFile, 0)
	if e != nil {
		return e
	}
	var out []string
	for _, decl := range f.Decls {
		d, ok := decl.(*ast.GenDecl)
		if !ok || d.Tok != token.TYPE {
			continue
		}
		for _, spec := range d.Specs {
			t := spec.(*ast.TypeSpec)
			if !t.Assign.IsValid() {
				out = append(out, t.Name.Name)
			}
		}
	}
	_, e = io.WriteString(dst, strings.Join(out, "\n"))
	return e
}
func TypeAliasIndex(input string) (string, error) {

	raw, err := wireTypeAliasIndex(input)
	if err != nil {
		return "", err
	}
	var dst bytes.Buffer
	if err := ConvertTypeAliasIndex(bytes.NewReader(raw), &dst); err != nil {
		return "", err
	}
	return dst.String(), nil
}
