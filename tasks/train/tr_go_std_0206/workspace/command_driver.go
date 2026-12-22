package timelinerepeat

import (
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"strconv"
	"strings"
)

type CommandOptions struct {
	Limit  int
	Format string
}
type ItemResult struct {
	Argument   string
	Ordinal    int
	Report     string
	Diagnostic string
}

// DecodeOptions rejects unknown options and lets -- delimit file names.
func DecodeOptions(argv []string) (CommandOptions, []string, error) {
	var o CommandOptions
	f := flag.NewFlagSet("timeline_repeat", flag.ContinueOnError)
	f.SetOutput(io.Discard)
	f.IntVar(&o.Limit, "limit", 65536, "maximum size of a single input in bytes")
	f.StringVar(&o.Format, "format", "json", "output dialect: json or tsv")
	if err := f.Parse(argv); err != nil {
		return CommandOptions{}, nil, err
	}
	if o.Limit < 1 || o.Limit > 1048576 {
		return CommandOptions{}, nil, fmt.Errorf("limit out of bounds")
	}
	if o.Format != "json" && o.Format != "tsv" && o.Format != "coverage" {
		return CommandOptions{}, nil, fmt.Errorf("unknown format %q", o.Format)
	}
	args := f.Args()
	if len(args) == 0 {
		args = []string{"-"}
	}
	return o, args, nil
}
func readLimited(r io.Reader, budget int) ([]byte, error) {
	data, e := io.ReadAll(io.LimitReader(r, int64(budget)+1))
	if e != nil {
		return nil, e
	}
	if len(data) > budget {
		return nil, fmt.Errorf("input exceeds %d bytes", budget)
	}
	return data, nil
}

// Drive accepts virtual files, one optional "-" for stdin, and an isolated output sink.
// A bad document is reported as a row. Transport failures abort without emitting any
// completed document rows. The caller retains ownership of all injected streams.
func Drive(argv []string, root fs.FS, in io.Reader, out io.Writer) error {
	opt, args, e := DecodeOptions(argv)
	if e != nil {
		return e
	}
	var rows []ItemResult
	used := false
	for i, name := range args {
		var data []byte
		if name == "-" {
			if used {
				return fmt.Errorf("stdin already consumed")
			}
			used = true
			data, e = readLimited(in, opt.Limit)
		} else {
			if !fs.ValidPath(name) || name == "." {
				return fmt.Errorf("invalid file name %q", name)
			}
			f, openErr := root.Open(name)
			if openErr != nil {
				return openErr
			}
			data, e = readLimited(f, opt.Limit)
			closeErr := f.Close()
			if e == nil {
				e = closeErr
			}
		}
		if e != nil {
			return fmt.Errorf("input %s: %w", name, e)
		}
		row := ItemResult{Argument: name, Ordinal: i + 1}
		report, docErr := TimelineRepeat(string(data))
		if docErr != nil {
			row.Diagnostic = docErr.Error()
		} else {
			row.Report = report
		}
		rows = append(rows, row)
	}
	if opt.Format == "coverage" {
		return exportCoverage(out, rows)
	}
	if opt.Format == "json" {
		return json.NewEncoder(out).Encode(rows)
	}
	w := csv.NewWriter(out)
	w.Comma = '\t'
	for _, r := range rows {
		if e = w.Write([]string{strconv.Itoa(r.Ordinal), r.Argument, r.Report, r.Diagnostic}); e != nil {
			return e
		}
	}
	w.Flush()
	return w.Error()
}

func exportCoverage(dst io.Writer, rows []ItemResult) error {
	timelines := make([][][2]int, 0, len(rows))
	for _, r := range rows {
		if r.Diagnostic != "" {
			timelines = append(timelines, nil)
			continue
		}
		blocks := make([][2]int, 0)
		if r.Report != "" {
			for _, seg := range strings.Split(r.Report, ",") {
				_, span, ok := strings.Cut(seg, "@")
				a, b, has := strings.Cut(span, "+")
				start, e := strconv.Atoi(a)
				length, f := strconv.Atoi(b)
				if !ok || !has || e != nil || f != nil || length < 1 {
					return fmt.Errorf("invalid segment receipt %q", seg)
				}
				if n := len(blocks); n > 0 && blocks[n-1][1] <= start {
					blocks[n-1][1] = start + length
				} else {
					blocks = append(blocks, [2]int{start, start + length})
				}
			}
		}
		timelines = append(timelines, blocks)
	}
	return json.NewEncoder(dst).Encode(timelines)
}
