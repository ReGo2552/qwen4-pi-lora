package broadsheetchg

import (
	"context"
)

type Entry struct {
	Lane int
	Kind string
	N    int
}
type Print struct {
	Lane  int
	Value int
}
type Tally struct {
	Consumed int
	Printed  int
	Ended    int
}
type Shelf struct {
	open  map[int]*Page
	order []int
}

func rack() *Shelf { return &Shelf{open: make(map[int]*Page)} }
func (s *Shelf) put(id int) *Page {
	if item, ok := s.open[id]; ok {
		return item
	}
	item := new(Page)
	s.open[id] = item
	s.order = append(s.order, id)
	return item
}
func (s *Shelf) finish(id int) []int {
	item, ok := s.open[id]
	if !ok {
		return nil
	}
	delete(s.open, id)
	for j, key := range s.order {
		if key == id {
			s.order = append(s.order[:j], s.order[j+1:]...)
			break
		}
	}
	return item.Finish()
}

// closeOrder returns an owned list; removing an item during iteration must not shuffle this list.
func (s *Shelf) closeOrder() []int {
	order := append([]int(nil), s.order...)
	for l, r := 0, len(order)-1; l < r; l, r = l+1, r-1 {
		order[l], order[r] = order[r], order[l]
	}
	return order
}
func Run(ctx context.Context, in <-chan Entry, out chan<- Print) (Tally, error) {
	var tally Tally
	book := rack()
	publish := func(id int, rows []int) error {
		for _, v := range rows {
			if err := ctx.Err(); err != nil {
				return err
			}
			select {
			case out <- Print{id, v}:
				tally.Printed++
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		return nil
	}
	for {
		if err := ctx.Err(); err != nil {
			return tally, err
		}
		select {
		case <-ctx.Done():
			return tally, ctx.Err()
		case item, ok := <-in:
			if !ok {
				for _, id := range book.closeOrder() {
					if err := publish(id, book.finish(id)); err != nil {
						return tally, err
					}
					tally.Ended++
				}
				return tally, nil
			}
			if item.Kind != "/" {
				tally.Consumed++
			}
			if item.Kind == "/" {
				if _, present := book.open[item.Lane]; present {
					if err := publish(item.Lane, book.finish(item.Lane)); err != nil {
						return tally, err
					}
					tally.Ended++
				}
				continue
			}
			if err := publish(item.Lane, book.put(item.Lane).Input(item.Kind, item.N)); err != nil {
				return tally, err
			}
		}
	}
}
