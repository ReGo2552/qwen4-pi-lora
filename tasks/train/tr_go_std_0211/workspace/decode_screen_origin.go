package screenorigin

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

type document struct {
	Width, Height, Descriptor int
	BGR                       string
	pixels                    []byte
}

func decodeScreenOrigin(raw string) (document, error) {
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

	if d.Width < 1 || d.Height < 1 || d.Width > 512 || d.Height > 512 || d.Descriptor&^0x20 != 0 {
		return d, fmt.Errorf("unsupported header")
	}
	buf, e := hex.DecodeString(d.BGR)
	if e != nil || len(buf) != 3*d.Width*d.Height {
		return d, fmt.Errorf("pixel buffer length")
	}
	d.pixels = buf
	return d, nil
}
