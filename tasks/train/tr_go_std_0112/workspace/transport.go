package copiedformularefs

import (
	"encoding/json"
	"fmt"
	"io"
)

// Request and Reply are the JSON transport used by the desktop batch window.
type Request struct {
	Ticket   string
	Document string
}
type Reply struct {
	Ticket  string
	Output  string
	Invalid bool
}

// Batch continues after a bad document but stops on transport or encoding errors.
func Batch(src io.Reader, dst io.Writer) error {
	in := json.NewDecoder(src)
	out := json.NewEncoder(dst)
	for {
		var req Request
		if e := in.Decode(&req); e != nil {
			if e == io.EOF {
				return nil
			}
			return fmt.Errorf("decode batch: %w", e)
		}
		if req.Ticket == "" {
			return fmt.Errorf("missing ticket")
		}
		result, err := CopiedFormulaRefs(req.Document)
		reply := Reply{Ticket: req.Ticket}
		if err != nil {
			reply.Invalid = true
		} else {
			reply.Output = result
		}
		if e := out.Encode(reply); e != nil {
			return fmt.Errorf("encode reply: %w", e)
		}
	}
}
