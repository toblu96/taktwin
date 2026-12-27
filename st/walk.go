package st

import "reflect"

// Walk calls visit with every declaration, statement and expression of a part of a program, such
// as a POU's body, in the order they are written, for reading a program without running it.
func Walk(part any, visit func(node any)) { walk(reflect.ValueOf(part), visit) }

func walk(v reflect.Value, visit func(any)) {
	switch v.Kind() {
	case reflect.Interface, reflect.Pointer:
		if v.IsNil() {
			return
		}
		if v.Kind() == reflect.Pointer {
			visit(v.Interface())
		}
		walk(v.Elem(), visit)
	case reflect.Struct:
		for i := range v.NumField() {
			walk(v.Field(i), visit)
		}
	case reflect.Slice:
		for i := range v.Len() {
			walk(v.Index(i), visit)
		}
	}
}
