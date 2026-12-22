package lanternprism

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func readLevels(text string) Levels {
	var s Levels
	for i, b := range text {
		n, e := strconv.ParseUint(string(b), 16, 8)
		if e != nil {
			panic(e)
		}
		s[i] = int(n)
	}
	return s
}
func runCase(t *testing.T, source string) {
	t.Helper()
	var d *Desk
	seen := map[uint64]*Ticket{}
	for lineNo, ln := range strings.Split(strings.TrimSpace(source), "\n") {
		f := strings.Fields(ln)
		if len(f) == 0 {
			continue
		}
		num := func(i int) int {
			n, e := strconv.Atoi(f[i])
			if e != nil {
				t.Fatal(e)
			}
			return n
		}
		switch f[0] {
		case "OPEN":
			d = Open(readLevels(f[1]))
		case "SET":
			d.Install(readLevels(f[1]))
		case "POST":
			q := Command{num(1), num(2), num(3), num(4), num(5) != 0}
			w := d.Offer(q)
			if w == nil {
				t.Fatalf("valid POST rejected at %s", ln)
			}
			seen[w.ID()] = w
		case "DROP":
			if !d.Withdraw(uint64(num(1))) {
				t.Fatal("withdraw rejected", ln)
			}
		case "PULSE":
			got := d.Pulse()
			var want []uint64
			for _, field := range f[2:] {
				parts := strings.SplitN(field, "=", 2)
				id, e := strconv.ParseUint(parts[0], 10, 64)
				if e != nil {
					t.Fatal(e)
				}
				want = append(want, id)
				if !slices.Contains(got, id) {
					t.Fatalf("round %d failed to serve %d; got %v", lineNo, id, got)
				}
				value, e := seen[id].Wait(context.Background())
				if e != nil || value != readLevels(parts[1]) {
					t.Fatalf("ticket %d saw %+v / %v", id, value, e)
				}
			}
			if !slices.Equal(want, got) || d.View() != readLevels(f[1]) {
				t.Fatal(fmt.Sprintf("round %d: got ids=%v levels=%v want %s", lineNo, got, d.View(), ln))
			}
		default:
			t.Fatalf("bad example operation %q", ln)
		}
	}
}
