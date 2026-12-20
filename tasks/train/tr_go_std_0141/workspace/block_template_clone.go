package blocktemplateclone

import (
	"strings"
	"text/template"
)

func RenderVariant(base *template.Template, overlay string, data any) (string, error) {
	t := base
	var e error
	if overlay != "" {
		if _, e = t.Parse(overlay); e != nil {
			return "", e
		}
	}
	var b strings.Builder
	if e = t.ExecuteTemplate(&b, "card", data); e != nil {
		return "", e
	}
	return b.String(), nil
}
