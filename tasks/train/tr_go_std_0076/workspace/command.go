package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

type BundleMethodsRequest struct {
	Input string `json:"input"`
}
type BundleMethodsReply struct {
	Output string `json:"output"`
}

// Process a stream of requests in order; one malformed request stops the stream.
func runBundleMethods(args []string, src io.Reader, dst io.Writer) error {
	if len(args) == 0 {
		b, err := io.ReadAll(src)
		if err != nil {
			return err
		}
		result, err := BundleMethods(string(b))
		if err != nil {
			return err
		}
		_, err = io.WriteString(dst, result)
		return err
	}
	if len(args) != 1 || args[0] != "--records" {
		return fmt.Errorf("usage: zip_sheet_store [--records]")
	}
	in := json.NewDecoder(src)
	out := json.NewEncoder(dst)
	for index := 1; ; index++ {
		var item BundleMethodsRequest
		err := in.Decode(&item)
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return fmt.Errorf("record %d: %w", index, err)
		}
		value, err := BundleMethods(item.Input)
		if err != nil {
			return fmt.Errorf("record %d: %w", index, err)
		}
		if err := out.Encode(BundleMethodsReply{value}); err != nil {
			return err
		}
	}
}
func main() {
	if err := runBundleMethods(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
