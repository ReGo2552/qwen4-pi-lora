package notebooktabs

type Page struct{ tabs []int }

func (s *Page) Input(kind string, n int) []int {
	switch kind {
	case "touch", "tabclose":
		for i, x := range s.tabs {
			if x == n {
				s.tabs = s.tabs[:i]
				break
			}
		}
		if kind == "touch" {
			s.tabs = append(s.tabs, n)
		}
	case "list":
		var out []int
		for i := len(s.tabs) - 1; i >= 0; i-- {
			out = append(out, s.tabs[i])
		}
		return out
	}
	return nil
}
func (s *Page) Finish() []int { return nil }
