package rollwriter

import (
	"bytes"
	"errors"
	"io"
	"strconv"
	"strings"
	"sync"
	"testing"
)

type narrow struct {
	body  bytes.Buffer
	limit int
	errs  error
}

func (s *narrow) Write(p []byte) (int, error) {
	if s.errs != nil {
		return 0, s.errs
	}
	if len(p) > s.limit {
		p = p[:s.limit]
	}
	n, _ := s.body.Write(p)
	return n, nil
}
func TestPartialWritesMakeProgress(t *testing.T) {
	d := &narrow{limit: 2}
	tape := New(d)
	if e := tape.Record([]string{"basil", "tea"}); e != nil {
		t.Fatalf("short write with progress abandoned: %v", e)
	}
	if d.body.String() != "basil\ntea\n" || tape.Written() != 1 {
		t.Fatal(d.body.String(), tape.Written())
	}
	d.limit = 0
	if e := tape.Record([]string{"x"}); !errors.Is(e, io.ErrShortWrite) {
		t.Fatal(e)
	}
	d.errs = errors.New("paper")
	if e := tape.Record([]string{"q"}); !errors.Is(e, d.errs) || tape.Written() != 1 {
		t.Fatal(e, tape.Written())
	}
}
func TestReceiptsStayTogether(t *testing.T) {
	d := &narrow{limit: 1}
	tape := New(d)
	var g sync.WaitGroup
	for i := 0; i < 12; i++ {
		g.Add(1)
		go func(i int) {
			defer g.Done()
			s := strconv.Itoa(i)
			if err := tape.Record([]string{s + ":item", s + ":total"}); err != nil {
				t.Error(err)
			}
		}(i)
	}
	g.Wait()
	lines := strings.Fields(d.body.String())
	if len(lines) != 24 {
		t.Fatalf("receipt lines: %q", lines)
	}
	for j := 0; j < len(lines); j += 2 {
		if strings.TrimSuffix(lines[j], ":item") != strings.TrimSuffix(lines[j+1], ":total") {
			t.Fatal(lines)
		}
	}
}
