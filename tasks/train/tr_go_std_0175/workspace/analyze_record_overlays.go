package recordoverlays

import (
	"fmt"
	"strings"
)

func materializeRecordOverlays(doc document) (string, error) {

	offset := map[string]int64{}
	var end int64
	var list []string
	for _, v := range doc.Fields {
		start := end
		if v.Redefines != "" {
			start = offset[v.Redefines]
		}
		offset[v.Name] = start
		size := int64(v.Bytes) * int64(v.Occurs)
		end = start + size
		list = append(list, fmt.Sprintf("%s@%d:%d", v.Name, start, size))
	}
	return fmt.Sprintf("%s;size=%d", strings.Join(list, ","), end), nil
}

// RecordOverlays reports the outcome for a complete input; failed parses never return partial data.
func RecordOverlays(raw string) (string, error) {
	doc, err := decodeRecordOverlays(raw)
	if err != nil {
		return "", err
	}
	return materializeRecordOverlays(doc)
}
