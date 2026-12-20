package rollwriter

import (
	"io"
	"strings"
	"sync"
)

type Tape struct {
	mu      sync.Mutex
	dest    io.Writer
	written uint64
}

func New(w io.Writer) *Tape     { return &Tape{dest: w} }
func (t *Tape) Written() uint64 { t.mu.Lock(); defer t.mu.Unlock(); return t.written }
func (t *Tape) Record(lines []string) error {
	var b strings.Builder
	for _, line := range lines {
		b.WriteString(line)
		b.WriteByte('\n')
	}
	data := []byte(b.String())
	t.mu.Lock()
	defer t.mu.Unlock()
	for len(data) > 0 {
		n, e := t.dest.Write(data)
		if n < 0 || n > len(data) {
			return io.ErrShortWrite
		}
		data = data[n:]
		if e != nil {
			return e
		}
		if len(data) > 0 {
			return io.ErrShortWrite
		}
	}
	t.written++
	return nil
}
