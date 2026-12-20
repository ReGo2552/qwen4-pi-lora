package embeddedcolumnlist

import (
	"fmt"
	"reflect"
)

func ColumnsFor(v any) ([]string, error) {
	t := reflect.TypeOf(v)
	for t != nil && t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t == nil || t.Kind() != reflect.Struct {
		return nil, fmt.Errorf("struct required")
	}
	var names []string
	for _, f := range reflect.VisibleFields(t) {
		if !f.IsExported() || f.Anonymous {
			continue
		}
		name, explicit := f.Tag.Lookup("column")
		if !explicit || name == "" {
			name = f.Name
		}
		if name == "" || name == "-" {
			continue
		}
		names = append(names, name)
	}
	return names, nil
}
