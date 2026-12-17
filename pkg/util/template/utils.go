package template

import (
	"reflect"
)

// Embed embeds the given value into data.
func Embed(data map[string]any, value any) {
	v := reflect.ValueOf(value)
	typ := v.Type()
	switch typ.Kind() {
	case reflect.Pointer:
		Embed(data, v.Elem().Interface())
	case reflect.Struct:
		// Promote the fields of embedded structs, as Go does: outer fields win.
		for i := range typ.NumField() {
			f := v.Field(i)
			if typ.Field(i).Anonymous && f.Kind() == reflect.Struct {
				Embed(data, f.Interface())
			}
		}
		for i := range typ.NumField() {
			data[typ.Field(i).Name] = v.Field(i).Interface()
		}
	case reflect.Map:
		if typ.Key().Kind() != reflect.String {
			panic("template: can only embed string-keyed map")
		}
		iter := v.MapRange()
		for iter.Next() {
			k := iter.Key().String()
			v := iter.Value().Interface()
			data[k] = v
		}
	default:
		panic("template: unsupported value kind: " + typ.Kind().String())
	}
}
