package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

type RecordOffsetsRequest struct {
	Input string `json:"input"`
}
type RecordOffsetsReply struct {
	Output string `json:"output"`
}

// Process a stream of requests in order; one malformed request stops the stream.
func runRecordOffsets(args []string, src io.Reader, dst io.Writer) error {
	if len(args) == 0 {
		b, err := io.ReadAll(src)
		if err != nil {
			return err
		}
		result, err := RecordOffsets(string(b))
		if err != nil {
			return err
		}
		_, err = io.WriteString(dst, result)
		return err
	}
	if len(args) != 1 || args[0] != "--records" {
		return fmt.Errorf("usage: csv_record_meter [--records]")
	}
	in := json.NewDecoder(src)
	out := json.NewEncoder(dst)
	for index := 1; ; index++ {
		var item RecordOffsetsRequest
		err := in.Decode(&item)
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return fmt.Errorf("record %d: %w", index, err)
		}
		value, err := RecordOffsets(item.Input)
		if err != nil {
			return fmt.Errorf("record %d: %w", index, err)
		}
		if err := out.Encode(RecordOffsetsReply{value}); err != nil {
			return err
		}
	}
}
func main() {
	if err := runRecordOffsets(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
