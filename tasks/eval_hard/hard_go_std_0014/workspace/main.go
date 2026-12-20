package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
)

// Envelope formats allow desktop and batch clients to share a transformation
// without hiding a partial report if a later record is rejected.
type Options struct {
	Format string
	Pretty bool
}

type BatchError struct {
	Index int
	Err   error
}

func (e BatchError) Error() string {
	return fmt.Sprintf("record %d: %v", e.Index, e.Err)
}

func (e BatchError) Unwrap() error { return e.Err }

func transform(raw json.RawMessage) (Output, error) {
	var request Input
	var zero Output
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&request); err != nil {
		return zero, fmt.Errorf("decode request: %w", err)
	}
	return Solve(request)
}

func requireEnd(dec *json.Decoder) error {
	var tail json.RawMessage
	switch err := dec.Decode(&tail); {
	case errors.Is(err, io.EOF):
		return nil
	case err != nil:
		return err
	default:
		return errors.New("expected a single document")
	}
}

func Execute(r io.Reader, w io.Writer, cfg Options) error {
	// Rendering is transactional: Nothing is written until all inputs pass.
	dec := json.NewDecoder(bufio.NewReader(r))
	var staged bytes.Buffer
	enc := json.NewEncoder(&staged)
	enc.SetEscapeHTML(false)
	if cfg.Pretty {
		enc.SetIndent("", "  ")
	}
	render := func(index int, raw json.RawMessage) error {
		value, err := transform(raw)
		if err != nil {
			return BatchError{Index: index, Err: err}
		}
		if err := enc.Encode(value); err != nil {
			return BatchError{Index: index, Err: err}
		}
		return nil
	}
	switch cfg.Format {
	case "", "single":
		var raw json.RawMessage
		if err := dec.Decode(&raw); err != nil {
			return err
		}
		if err := requireEnd(dec); err != nil {
			return err
		}
		if err := render(1, raw); err != nil {
			return err
		}
	case "stream":
		for index := 1; ; index++ {
			var raw json.RawMessage
			err := dec.Decode(&raw)
			if errors.Is(err, io.EOF) {
				break
			}
			if err != nil {
				return BatchError{Index: index, Err: err}
			}
			if err := render(index, raw); err != nil {
				return err
			}
		}
	default:
		return fmt.Errorf("unknown input format %q", cfg.Format)
	}
	_, err := io.Copy(w, &staged)
	return err
}

func executeArgs(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("report", flag.ContinueOnError)
	flags.SetOutput(stderr)
	cfg := Options{}
	flags.StringVar(&cfg.Format, "format", "single", "single JSON document or stream")
	flags.BoolVar(&cfg.Pretty, "pretty", false, "indent the report")
	var source string
	flags.StringVar(&source, "input", "-", "input file, or - for stdin")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if flags.NArg() != 0 {
		fmt.Fprintln(stderr, "unexpected positional arguments")
		return 2
	}
	if source != "-" {
		file, err := os.Open(source)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		defer file.Close()
		stdin = file
	}
	if err := Execute(stdin, stdout, cfg); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}

func main() {
	os.Exit(executeArgs(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
