package main

import (
	"bytes"
	"go/parser"
	"go/token"
	"io"
	"regexp"
	"strconv"
)

func wireCommentMarks(raw string) ([]byte, error) { return []byte(raw), nil }
func ConvertCommentMarks(src io.Reader, dst io.Writer) error {

	b, e := io.ReadAll(src)
	if e != nil {
		return e
	}
	f, e := parser.ParseFile(token.NewFileSet(), "notes.go", b, parser.ParseComments)
	if e != nil {
		return e
	}
	needle := regexp.MustCompile("(^|[^\\pL\\pN_])TODO($|[^\\pL\\pN_])")
	count := 0
	for _, group := range f.Comments {
		for _, c := range group.List {
			if needle.MatchString(c.Text) && len(group.List) == 1 {
				count++
			}
		}
	}
	_, e = io.WriteString(dst, strconv.Itoa(count))
	return e
}
func CommentMarks(input string) (string, error) {

	raw, err := wireCommentMarks(input)
	if err != nil {
		return "", err
	}
	var dst bytes.Buffer
	if err := ConvertCommentMarks(bytes.NewReader(raw), &dst); err != nil {
		return "", err
	}
	return dst.String(), nil
}
