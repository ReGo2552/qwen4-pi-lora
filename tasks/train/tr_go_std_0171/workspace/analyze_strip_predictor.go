package strippredictor

import (
	"encoding/hex"
	"fmt"
	"strings"
)

func materializeStripPredictor(doc document) (string, error) {

	row := doc.Width * doc.Channels
	var out []string
	for i, src := range doc.Strips {
		data, err := hex.DecodeString(src)
		if err != nil || len(data) == 0 || len(data)%row != 0 {
			return "", fmt.Errorf("strip %d: incomplete scanline", i)
		}
		count := len(data) / row
		if count > doc.RowsPerStrip || (i < len(doc.Strips)-1 && count != doc.RowsPerStrip) {
			return "", fmt.Errorf("strip %d: %d rows", i, count)
		}
		for start := 0; start < len(data); start += row {
			if doc.Predictor == 2 {
				for j := max(doc.Channels, start); j < start+row; j++ {
					data[j] += data[j-doc.Channels]
				}
			}
			out = append(out, hex.EncodeToString(data[start:start+row]))
		}
	}
	return strings.Join(out, "/"), nil
}

// StripPredictor reports the outcome for a complete input; failed parses never return partial data.
func StripPredictor(raw string) (string, error) {
	doc, err := decodeStripPredictor(raw)
	if err != nil {
		return "", err
	}
	return materializeStripPredictor(doc)
}
