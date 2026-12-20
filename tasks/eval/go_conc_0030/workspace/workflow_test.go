package walkshelf

import (
	"slices"
	"testing"
)

type catalogRow struct {
	number int
	label  string
}

func shelfIndex(s *Shelf, limit int) []catalogRow {
	var rows []catalogRow
	if limit <= 0 {
		return rows
	}
	s.Walk(func(e Entry) bool {
		rows = append(rows, catalogRow{number: len(rows) + 1, label: e.ID + ": " + e.Title})
		return len(rows) < limit
	})
	return rows
}
func TestLibraryIndex(t *testing.T) {
	shelf := New()
	shelf.Put("Z", "Zinnias")
	shelf.Put("R", "Roads")
	shelf.Put("M", "Maps")
	if one := shelfIndex(shelf, 1); !slices.Equal(one, []catalogRow{{1, "M: Maps"}}) {
		t.Fatal(one)
	}
	if all := shelfIndex(shelf, 9); !slices.Equal(all, []catalogRow{{1, "M: Maps"}, {2, "R: Roads"}, {3, "Z: Zinnias"}}) {
		t.Fatal(all)
	}
	shelf.Remove("M")
	shelf.Put("R", "Rail")
	if first := shelfIndex(shelf, 1); !slices.Equal(first, []catalogRow{{1, "R: Rail"}}) {
		t.Fatal(first)
	}
}
func TestEmptyIndexDoesNotFabricateEntries(t *testing.T) {
	shelf := New()
	if r := shelfIndex(shelf, 4); len(r) != 0 {
		t.Fatal(r)
	}
	shelf.Put("A", "Aster")
	if r := shelfIndex(shelf, 0); len(r) != 0 {
		t.Fatal(r)
	}
	if title, ok := shelf.Lookup("A"); !ok || title != "Aster" {
		t.Fatal(title, ok)
	}
}
