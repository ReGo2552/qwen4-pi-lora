package inheritedtransitions

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
)

// Frames reads concatenated <decimal length>:<bytes>, documents from a bench
// spool. Each successful body is printed as a JSON string on its own line;
// rejected documents are null. Malformed framing stops without a partial row.
func Frames(r io.Reader, w io.Writer) error {
	b := bufio.NewReader(r)
	enc := json.NewEncoder(w)
	for {
		first, e := b.ReadByte()
		if e == io.EOF {
			return nil
		}
		if e != nil {
			return e
		}
		if first < '0' || first > '9' {
			return fmt.Errorf("length missing")
		}
		n := int(first - '0')
		for {
			c, err := b.ReadByte()
			if err != nil {
				return fmt.Errorf("incomplete length: %w", err)
			}
			if c == ':' {
				break
			}
			if c < '0' || c > '9' || n == 0 {
				return fmt.Errorf("bad length spelling")
			}
			n = n*10 + int(c-'0')
			if n > 1048576 {
				return fmt.Errorf("document too large")
			}
		}
		body := make([]byte, n)
		if _, e := io.ReadFull(b, body); e != nil {
			return fmt.Errorf("short document: %w", e)
		}
		delim, e := b.ReadByte()
		if e != nil || delim != ',' {
			return fmt.Errorf("missing frame comma")
		}
		note, e := InheritedTransitions(string(body))
		if e != nil {
			if err := enc.Encode(nil); err != nil {
				return err
			}
			continue
		}
		if e := enc.Encode(note); e != nil {
			return e
		}
	}
}
