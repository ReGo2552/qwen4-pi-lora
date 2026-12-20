package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
	"text/scanner"
)

func wireLegendTokens(raw string) ([]byte, error) { return []byte(raw), nil }
func ConvertLegendTokens(src io.Reader, dst io.Writer) error {

	var s scanner.Scanner
	s.Init(src)
	s.Mode = scanner.ScanIdents | scanner.ScanStrings | scanner.ScanRawStrings | scanner.ScanComments
	var scanErr error
	s.Error = func(sc *scanner.Scanner, msg string) {
		if scanErr == nil {
			scanErr = fmt.Errorf("%s: %s", sc.Position.String(), msg)
		}
	}
	var words []string
	for tok := s.Scan(); tok != scanner.EOF; tok = s.Scan() {
		switch tok {
		case scanner.Ident:
			words = append(words, "ID:"+s.TokenText())
		case scanner.String, scanner.RawString:
			v, e := strconv.Unquote(s.TokenText())
			if e != nil {
				return e
			}
			b, e := json.Marshal(v)
			if e != nil {
				return e
			}
			words = append(words, "STR:"+string(b))
		case '=':
			words = append(words, "EQ")
		default:
			return fmt.Errorf("unsupported token %q", s.TokenText())
		}
	}
	if scanErr != nil {
		return scanErr
	}
	_, e := io.WriteString(dst, strings.Join(words, "\n"))
	return e
}
func LegendTokens(input string) (string, error) {

	raw, err := wireLegendTokens(input)
	if err != nil {
		return "", err
	}
	var dst bytes.Buffer
	if err := ConvertLegendTokens(bytes.NewReader(raw), &dst); err != nil {
		return "", err
	}
	return dst.String(), nil
}
