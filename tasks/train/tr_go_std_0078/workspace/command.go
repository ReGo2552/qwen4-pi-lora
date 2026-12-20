package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

// -check consumes and validates the input with the actual domain parser but emits no output.
// -value supplies one literal record so shell users do not need a temporary input file.
func runTypeAliasIndex(args []string, src io.Reader, dst io.Writer) error {
	opts := flag.NewFlagSet("go_alias_rename", flag.ContinueOnError)
	opts.SetOutput(io.Discard)
	check := opts.Bool("check", false, "validate only")
	literal := opts.String("value", "", "literal source")
	if err := opts.Parse(args); err != nil {
		return err
	}
	if opts.NArg() != 0 {
		return fmt.Errorf("unexpected positional argument %q", opts.Arg(0))
	}
	given := false
	opts.Visit(func(f *flag.Flag) {
		if f.Name == "value" {
			given = true
		}
	})
	var raw string
	if given {
		raw = *literal
	} else {
		b, err := io.ReadAll(src)
		if err != nil {
			return err
		}
		raw = string(b)
	}
	val, err := TypeAliasIndex(raw)
	if err != nil {
		return err
	}
	if *check {
		return nil
	}
	_, err = io.WriteString(dst, val)
	return err
}
func main() {
	if err := runTypeAliasIndex(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
