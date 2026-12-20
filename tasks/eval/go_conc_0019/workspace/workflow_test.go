package displaycache

import (
	"strings"
	"testing"
)

type posterFile struct {
	renderings int
	contents   map[string]string
}

func (p *posterFile) render(key string) func() string {
	return func() string { p.renderings++; return strings.ToUpper(p.contents[key]) }
}
func TestEditionChangeOnDisk(t *testing.T) {
	c := New()
	files := posterFile{contents: map[string]string{"small": "rain", "large": "sun"}}
	if got := c.Read("small", files.render("small")); got != "RAIN" {
		t.Fatal(got)
	}
	if got := c.Read("large", files.render("large")); got != "SUN" {
		t.Fatal(got)
	}
	files.contents["small"] = "storm"
	if got := c.Read("small", files.render("small")); got != "RAIN" {
		t.Fatal("cached edition", got)
	}
	c.Forget("small")
	if _, ok := c.Peek("small"); ok {
		t.Fatal("stale poster remained visible")
	}
	if got := c.Read("small", files.render("small")); got != "STORM" {
		t.Fatal(got)
	}
	if got := c.Read("large", files.render("large")); got != "SUN" {
		t.Fatal(got)
	}
	if files.renderings != 3 {
		t.Fatal(files.renderings)
	}
}
func TestEmptyRenderIsCached(t *testing.T) {
	c := New()
	c.Read("blank", func() string { return "" })
	v, ok := c.Peek("blank")
	if !ok || v != "" {
		t.Fatal(v, ok)
	}
	if got := c.Read("blank", func() string { t.Fatal("rerendered blank poster"); return "!" }); got != "" {
		t.Fatal(got)
	}
}
