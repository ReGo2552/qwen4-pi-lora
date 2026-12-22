package fieldlocations

import (
	"encoding/csv"
	"fmt"
	"io"
	"strings"
)

// FieldLocations is the entry point used by the local smoke tests.
func FieldLocations(raw string) (string, error) {

	r := csv.NewReader(strings.NewReader(raw))
	r.FieldsPerRecord = -1
	var records []string
	for {
		v, e := r.Read()
		if e == io.EOF {
			break
		}
		if e != nil {
			return "", e
		}
		var fields []string
		for i := range v {
			_, col := r.FieldPos(i)
			line := len(records) + 1
			fields = append(fields, fmt.Sprintf("%d:%d", line, col))
		}
		records = append(records, strings.Join(fields, ","))
	}
	return strings.Join(records, "\n"), nil
}
