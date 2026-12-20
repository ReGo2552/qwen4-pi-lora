package main

import (
	"bytes"
	"encoding/json"
	"io"
	"reflect"
	"testing"
)

func gradeCompareJSON(t *testing.T, got []byte, want string) {
	t.Helper()
	var actual, expected any
	dg := json.NewDecoder(bytes.NewReader(got))
	dg.UseNumber()
	if err := dg.Decode(&actual); err != nil {
		t.Fatalf("report is not JSON: %v: %s", err, got)
	}
	dw := json.NewDecoder(bytes.NewBufferString(want))
	dw.UseNumber()
	if err := dw.Decode(&expected); err != nil {
		t.Fatalf("invalid expected JSON: %v", err)
	}
	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("report = %s; want %s", got, want)
	}
}

type gradeCase struct {
	name    string
	request string
	want    string
}

func gradeSamples(t *testing.T, examples []gradeCase) {
	t.Helper()
	for _, ex := range examples {
		t.Run(ex.name, func(t *testing.T) {
			var out bytes.Buffer
			err := Execute(bytes.NewBufferString(ex.request), &out, Options{Format: "single"})
			if ex.want == "" {
				if err == nil || out.Len() != 0 {
					t.Fatalf("invalid input: err=%v partial=%q", err, out.String())
				}
				return
			}
			if err != nil {
				t.Fatalf("valid input rejected: %v", err)
			}
			gradeCompareJSON(t, out.Bytes(), ex.want)
		})
	}
}

var acceptanceCases = []gradeCase{
	{`cross boundaries`, `{"Commands":[{"At":1,"Kind":"at","N":5,"Whence":0},{"At":0,"Kind":"read","N":7,"Whence":0},{"At":0,"Kind":"read","N":2,"Whence":0}],"Parts":[{"Fill":0,"Len":2,"Repeat":2,"Source":"t","Start":1},{"Fill":65,"Len":2,"Repeat":1,"Source":"","Start":0},{"Fill":0,"Len":1,"Repeat":1,"Source":"u","Start":0}],"Sources":{"t":"abcde","u":"X"}}`, `[{"Data":"6362634141","Position":0,"Status":"ok"},{"Data":"62636263414158","Position":7,"Status":"ok"},{"Data":"","Position":7,"Status":"eof"}]`},
	{`relative and end`, `{"Commands":[{"At":-2,"Kind":"seek","N":0,"Whence":2},{"At":0,"Kind":"read","N":4,"Whence":0},{"At":-8,"Kind":"seek","N":0,"Whence":1},{"At":0,"Kind":"read","N":0,"Whence":0}],"Parts":[{"Fill":0,"Len":2,"Repeat":2,"Source":"t","Start":1},{"Fill":65,"Len":2,"Repeat":1,"Source":"","Start":0},{"Fill":0,"Len":1,"Repeat":1,"Source":"u","Start":0}],"Sources":{"t":"abcde","u":"X"}}`, `[{"Data":"","Position":5,"Status":"ok"},{"Data":"4158","Position":7,"Status":"eof"},{"Data":"","Position":7,"Status":"invalid"},{"Data":"","Position":7,"Status":"ok"}]`},
	{`large virtual`, `{"Commands":[{"At":9999998,"Kind":"at","N":2,"Whence":0},{"At":3,"Kind":"seek","N":0,"Whence":2},{"At":10000000,"Kind":"at","N":0,"Whence":0}],"Parts":[{"Fill":0,"Len":2,"Repeat":5000000,"Source":"t","Start":0}],"Sources":{"t":"abcde","u":"X"}}`, `[{"Data":"6162","Position":0,"Status":"ok"},{"Data":"","Position":10000003,"Status":"ok"},{"Data":"","Position":10000003,"Status":"ok"}]`},
	{`invalid offset`, `{"Commands":[{"At":-1,"Kind":"at","N":0,"Whence":0},{"At":9223372036854775807,"Kind":"seek","N":0,"Whence":0},{"At":1,"Kind":"seek","N":0,"Whence":1}],"Parts":[{"Fill":0,"Len":2,"Repeat":2,"Source":"t","Start":1},{"Fill":65,"Len":2,"Repeat":1,"Source":"","Start":0},{"Fill":0,"Len":1,"Repeat":1,"Source":"u","Start":0}],"Sources":{"t":"abcde","u":"X"}}`, `[{"Data":"","Position":0,"Status":"invalid"},{"Data":"","Position":9223372036854775807,"Status":"ok"},{"Data":"","Position":9223372036854775807,"Status":"invalid"}]`},
	{`out of clip`, `{"Commands":[],"Parts":[{"Fill":0,"Len":2,"Repeat":1,"Source":"t","Start":4}],"Sources":{"t":"abcde","u":"X"}}`, ``},
	{`cap`, `{"Commands":[],"Parts":[{"Fill":0,"Len":2,"Repeat":1099511627776,"Source":"","Start":0}],"Sources":{"t":"abcde","u":"X"}}`, ``},
	{`zero and fill`, `{"Commands":[{"At":0,"Kind":"read","N":5,"Whence":0}],"Parts":[{"Fill":0,"Len":0,"Repeat":1,"Source":"t","Start":5},{"Fill":255,"Len":1,"Repeat":4,"Source":"","Start":0}],"Sources":{"t":"abcde","u":"X"}}`, `[{"Data":"ffffffff","Position":4,"Status":"eof"}]`},
}

func TestAcceptanceCases(t *testing.T) { gradeSamples(t, acceptanceCases) }

func TestReaderAtPreservesTailAndCursor(t *testing.T) {
	in := Input{Sources: map[string]string{"x": "x?MN!"}, Parts: []Part{{Source: "x", Start: 1, Len: 3, Repeat: 4}, {Len: 2, Fill: 255, Repeat: 2}}}
	r, err := NewReel(in)
	if err != nil {
		t.Fatal(err)
	}
	want := []byte("?MN?MN?MN?MN\xff\xff\xff\xff")
	if _, err = r.Seek(3, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	for off := 0; off < len(want)+3; off++ {
		for size := 0; size <= 6; size++ {
			buf := bytes.Repeat([]byte{77}, size)
			n, e := r.ReadAt(buf, int64(off))
			expected := 0
			if off < len(want) {
				expected = min(size, len(want)-off)
			}
			if n != expected || n > 0 && !bytes.Equal(buf[:n], want[off:off+n]) || !bytes.Equal(buf[n:], bytes.Repeat([]byte{77}, size-n)) || (n < size) != (e == io.EOF) || (n == size && e != nil) {
				t.Fatalf("off %d size %d: got %x n=%d err=%v", off, size, buf, n, e)
			}
			saved, _ := r.Seek(0, io.SeekCurrent)
			if saved != 3 {
				t.Fatalf("ReadAt moved shared position to %d", saved)
			}
		}
	}
}
