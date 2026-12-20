package crossslips

import (
	"errors"
	"sync"
)

type Cell struct{ Row, Col int }
type Word struct {
	Row, Col  int
	Direction byte
	Text      string
}
type Ticket struct {
	owner  *Board
	number uint64
}
type ink struct {
	letter  byte
	writers [2]uint64
}
type glyph struct {
	at     Cell
	letter byte
	axis   int
}
type Snapshot struct {
	Words   int
	Letters map[Cell]byte
}

var ErrWord = errors.New("invalid crossword word")

type Board struct {
	mu         sync.Mutex
	rows, cols int
	serial     uint64
	cells      map[Cell]ink
	proofs     map[uint64][]glyph
	changed    chan struct{}
	waiters    int
}

func New(rows, cols int) *Board {
	return &Board{rows: rows, cols: cols, cells: map[Cell]ink{}, proofs: map[uint64][]glyph{}, changed: make(chan struct{})}
}
func (b *Board) layout(word Word) ([]glyph, error) {
	if word.Row < 0 || word.Col < 0 || word.Row >= b.rows || word.Col >= b.cols || len(word.Text) < 2 || len(word.Text) > 20 {
		return nil, ErrWord
	}
	axis, dr, dc := 0, 0, 1
	switch word.Direction {
	case 'H':
		if len(word.Text) > b.cols-word.Col {
			return nil, ErrWord
		}
	case 'V':
		axis, dr, dc = 1, 1, 0
		if len(word.Text) > b.rows-word.Row {
			return nil, ErrWord
		}
	default:
		return nil, ErrWord
	}
	var row []glyph
	for i := 0; i < len(word.Text); i++ {
		ch := word.Text[i]
		if ch < 'A' || ch > 'Z' {
			return nil, ErrWord
		}
		row = append(row, glyph{Cell{word.Row + i*dr, word.Col + i*dc}, ch, axis})
	}
	return row, nil
}
func (b *Board) Snapshot() Snapshot {
	b.mu.Lock()
	defer b.mu.Unlock()
	letters := make(map[Cell]byte, len(b.cells))
	for pos, g := range b.cells {
		letters[pos] = g.letter
	}
	return Snapshot{len(b.proofs), letters}
}
func (b *Board) Waiting() int { b.mu.Lock(); defer b.mu.Unlock(); return b.waiters }
