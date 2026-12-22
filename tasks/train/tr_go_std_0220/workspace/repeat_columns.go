package repeatcolumns

import (
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"strings"
)

type columnFlags []string

func (v *columnFlags) String() string { return strings.Join(*v, ",") }
func (v *columnFlags) Set(s string) error {
	r := csv.NewReader(strings.NewReader(s))
	rows, e := r.ReadAll()
	if e != nil {
		return e
	}
	if len(rows) != 1 {
		return fmt.Errorf("one CSV record required")
	}
	row := rows[0]
	*v = append((*v)[:0], row...)
	return nil
}

// RepeatColumns is the entry point used by the local smoke tests.
func RepeatColumns(raw string) (string, error) {

	var argv []string
	if e := json.Unmarshal([]byte(raw), &argv); e != nil {
		return "", e
	}
	f := flag.NewFlagSet("export", flag.ContinueOnError)
	f.SetOutput(io.Discard)
	v := columnFlags{}
	f.Var(&v, "column", "one CSV record")
	if e := f.Parse(argv); e != nil {
		return "", e
	}
	if f.NArg() != 0 {
		return "", fmt.Errorf("unexpected positional argument")
	}
	b, e := json.Marshal(v)
	return string(b), e
}
