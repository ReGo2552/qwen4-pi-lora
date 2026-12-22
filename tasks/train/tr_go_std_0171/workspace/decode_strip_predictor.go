package strippredictor

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

type document struct {
	Width, Channels, RowsPerStrip, Predictor int
	Strips                                   []string
}

func decodeStripPredictor(raw string) (document, error) {
	var d document
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.DisallowUnknownFields()
	if e := dec.Decode(&d); e != nil {
		return d, e
	}
	var extra any
	if e := dec.Decode(&extra); e != io.EOF {
		return d, fmt.Errorf("extra data after document")
	}

	if d.Width < 1 || d.Width > 4096 || d.Channels < 1 || d.Channels > 4 || d.RowsPerStrip < 1 || d.RowsPerStrip > 4096 || len(d.Strips) == 0 {
		return d, fmt.Errorf("invalid strip geometry")
	}
	if d.Predictor == 0 {
		d.Predictor = 2
	}
	if d.Predictor != 1 && d.Predictor != 2 {
		return d, fmt.Errorf("unsupported predictor: %d", d.Predictor)
	}

	return d, nil
}
