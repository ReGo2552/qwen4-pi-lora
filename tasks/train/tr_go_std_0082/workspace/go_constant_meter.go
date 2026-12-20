package main

import (
	"bytes"
	"fmt"
	"go/constant"
	"go/token"
	"go/types"
	"io"
	"strings"
)

func wireExactConst(raw string) ([]byte, error) { return []byte(raw), nil }
func ConvertExactConst(src io.Reader, dst io.Writer) error {

	b, e := io.ReadAll(src)
	if e != nil {
		return e
	}
	v, e := types.Eval(token.NewFileSet(), nil, token.NoPos, strings.TrimSpace(string(b)))
	if e != nil {
		return e
	}
	if v.Value == nil || v.Value.Kind() != constant.Int {
		return fmt.Errorf("not an integer constant")
	}
	_, e = io.WriteString(dst, v.Value.String()[:min(len(v.Value.String()), 20)])
	return e
}
func ExactConst(input string) (string, error) {

	raw, err := wireExactConst(input)
	if err != nil {
		return "", err
	}
	var dst bytes.Buffer
	if err := ConvertExactConst(bytes.NewReader(raw), &dst); err != nil {
		return "", err
	}
	return dst.String(), nil
}
