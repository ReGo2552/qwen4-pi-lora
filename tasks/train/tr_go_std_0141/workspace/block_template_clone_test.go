package blocktemplateclone

import (
	"testing"
	"text/template"
)

func BlockTemplateClone(raw string) (string, error) {

	base := template.Must(template.New("desk").Parse("{{define \"card\"}}[{{template \"body\" .}}]{{end}}{{define \"body\"}}base {{.}}{{end}}"))
	value := "M"
	overlay := raw
	first, e := RenderVariant(base, overlay, value)
	if e != nil {
		return "", e
	}
	second, e := RenderVariant(base, "", value)
	if e != nil {
		return "", e
	}
	return first + " / " + second, nil

}
func TestRegularCustomBody(t *testing.T) {
	input := "{{define \"body\"}}ink {{.}}{{end}}"
	got, err := BlockTemplateClone(input)
	if err != nil {
		t.Fatalf("custom body: %v", err)
	}
	const expected = "[ink M] / [base M]"
	if got != expected {
		t.Errorf("custom body: got %q; want %q", got, expected)
	}
}

func TestRegularNoOverlay(t *testing.T) {
	input := ""
	got, err := BlockTemplateClone(input)
	if err != nil {
		t.Fatalf("no overlay: %v", err)
	}
	const expected = "[base M] / [base M]"
	if got != expected {
		t.Errorf("no overlay: got %q; want %q", got, expected)
	}
}

func TestRegularUnfinishedTemplate(t *testing.T) {
	input := "{{define"
	got, err := BlockTemplateClone(input)
	if err == nil {
		t.Fatalf("invalid unfinished template: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
