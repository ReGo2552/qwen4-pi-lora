package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

// runFiles owns files it opens; "-" means the supplied standard stream.
// Input is opened first, so a bad source path never truncates the output.
func runFiles(args []string, stdin io.Reader, stdout, stderr io.Writer, process func(io.Reader, io.Writer) error) int {
	fs := flag.NewFlagSet("displayprefs", flag.ContinueOnError)
	fs.SetOutput(stderr)
	src := fs.String("in", "-", "input file, or - for stdin")
	dst := fs.String("out", "-", "output file, or - for stdout")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 0 {
		fmt.Fprintln(stderr, "unexpected arguments")
		return 2
	}
	if *src != "-" && *src == *dst {
		fmt.Fprintln(stderr, "input and output must differ")
		return 2
	}
	if *src != "-" {
		f, err := os.Open(*src)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		defer f.Close()
		stdin = f
	}
	if *dst != "-" {
		f, err := os.Create(*dst)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		if err = process(stdin, f); err != nil {
			f.Close()
			fmt.Fprintln(stderr, err)
			return 1
		}
		if err = f.Close(); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		return 0
	}
	if err := process(stdin, stdout); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}
func main() { os.Exit(runFiles(os.Args[1:], os.Stdin, os.Stdout, os.Stderr, PatchPreferences)) }
