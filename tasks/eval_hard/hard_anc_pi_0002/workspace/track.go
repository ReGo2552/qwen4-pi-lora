package captions

import (
	"fmt"
	"sort"
	"strings"
)

type Cue struct {
	ID      string `json:"id"`
	Window  Span   `json:"window"`
	Text    string `json:"text"`
	Speaker string `json:"speaker"`
}
type Chapter struct {
	Title string `json:"title"`
	At    int    `json:"at"`
}
type Track struct {
	Length   int       `json:"length"`
	Cues     []Cue     `json:"cues"`
	Chapters []Chapter `json:"chapters"`
}
type Fragment struct {
	ID      string `json:"id"`
	Part    int    `json:"part"`
	Window  Span   `json:"window"`
	Source  Span   `json:"source"`
	Text    string `json:"text"`
	Speaker string `json:"speaker"`
}
type Render struct {
	Duration int        `json:"duration"`
	Captions []Fragment `json:"captions"`
	Chapters []Chapter  `json:"chapters"`
}

func (t Track) Validate() error {
	if t.Length < 0 {
		return fmt.Errorf("negative track length")
	}
	seen := map[string]bool{}
	for i, c := range t.Cues {
		if strings.TrimSpace(c.ID) == "" || seen[c.ID] {
			return fmt.Errorf("duplicate or empty cue ID at %d", i)
		}
		seen[c.ID] = true
		if !c.Window.Valid(t.Length) || c.Window.Empty() {
			return fmt.Errorf("invalid cue %s: %s", c.ID, c.Window)
		}
		if strings.TrimSpace(c.Text) == "" {
			return fmt.Errorf("empty cue %s", c.ID)
		}
	}
	for i, c := range t.Chapters {
		if c.At < 0 || c.At >= t.Length || strings.TrimSpace(c.Title) == "" {
			return fmt.Errorf("invalid chapter %d", i)
		}
	}
	return nil
}
func (t Track) Clone() Track {
	t.Cues = append([]Cue{}, t.Cues...)
	t.Chapters = append([]Chapter{}, t.Chapters...)
	return t
}
func (t Track) BySpeaker(who string) []Cue {
	out := []Cue{}
	for _, c := range t.Cues {
		if c.Speaker == who {
			out = append(out, c)
		}
	}
	return out
}
func (t Track) Speakers() []string {
	set := map[string]bool{}
	for _, c := range t.Cues {
		if c.Speaker != "" {
			set[c.Speaker] = true
		}
	}
	xs := []string{}
	for s := range set {
		xs = append(xs, s)
	}
	sort.Strings(xs)
	return xs
}
func Project(t Track, m *EditMap) (Render, error) {
	if err := t.Validate(); err != nil {
		return Render{}, err
	}
	if m == nil || m.Original() != t.Length {
		return Render{}, fmt.Errorf("map length mismatch")
	}
	out := Render{Duration: m.Duration(), Captions: []Fragment{}, Chapters: []Chapter{}}
	for _, c := range t.Cues {
		parts, err := m.Parts(c.Window)
		if err != nil {
			return Render{}, err
		}
		for i, p := range parts {
			if i > 0 {
				break
			}
			out.Captions = append(out.Captions, Fragment{ID: c.ID, Part: i + 1, Window: p.Output, Source: p.Source, Text: c.Text, Speaker: c.Speaker})
		}
	}
	sort.SliceStable(out.Captions, func(i, j int) bool { return out.Captions[i].Window.Start < out.Captions[j].Window.Start })
	for _, ch := range t.Chapters {
		v, ok := m.AtSource(ch.At)
		if ok {
			out.Chapters = append(out.Chapters, Chapter{ch.Title, v})
		}
	}
	sort.SliceStable(out.Chapters, func(i, j int) bool { return out.Chapters[i].At < out.Chapters[j].At })
	return out, nil
}
func (r Render) Active(frame int) []Fragment {
	out := []Fragment{}
	if frame < 0 || frame >= r.Duration {
		return out
	}
	for _, c := range r.Captions {
		if c.Window.Contains(frame) {
			out = append(out, c)
		}
	}
	return out
}
func (r Render) ChapterAt(frame int) (Chapter, bool) {
	if frame < 0 || frame >= r.Duration {
		return Chapter{}, false
	}
	i := sort.Search(len(r.Chapters), func(i int) bool { return r.Chapters[i].At > frame })
	if i == 0 {
		return Chapter{}, false
	}
	return r.Chapters[i-1], true
}

type Coverage struct {
	Window                 Span
	Occupied, Silent, Peak int
}

func (r Render) Coverage(w Span) (Coverage, error) {
	if !w.Valid(r.Duration) {
		return Coverage{}, fmt.Errorf("query window out of range")
	}
	v := Coverage{Window: w, Silent: w.Len()}
	if w.Empty() {
		return v, nil
	}
	deltas := map[int]int{}
	for _, p := range r.Captions {
		hit, ok := p.Window.Intersect(w)
		if !ok {
			continue
		}
		deltas[hit.Start]++
		deltas[hit.End]--
	}
	points := make([]int, 0, len(deltas))
	for n := range deltas {
		points = append(points, n)
	}
	sort.Ints(points)
	last := w.Start
	active := 0
	for _, n := range points {
		if active > 0 {
			v.Occupied += n - last
			v.Silent -= n - last
		}
		active += deltas[n]
		if active > v.Peak {
			v.Peak = active
		}
		last = n
	}
	return v, nil
}
