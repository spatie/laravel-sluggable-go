package sluggable

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"

	"go.laravel.com/db"
)

func column[T any](value *T, name string) (reflect.Value, error) {
	for _, f := range db.Fields(reflect.TypeFor[T]()) {
		if f.Column == name {
			return f.Value(reflect.ValueOf(value).Elem()), nil
		}
	}
	return reflect.Value{}, fmt.Errorf("%w: no column %q on %T", ErrInvalidOptions, name, value)
}

func translations(value reflect.Value) (map[string]string, error) {
	encoded, err := json.Marshal(value.Interface())
	if err != nil {
		return nil, err
	}
	var result map[string]string
	if err := json.Unmarshal(encoded, &result); err != nil {
		return nil, fmt.Errorf("%w: translated columns must contain string-valued JSON objects: %w", ErrInvalidOptions, err)
	}
	if result == nil {
		result = map[string]string{}
	}
	return result, nil
}

func read[T any](value *T, name, locale, fallback string) (string, bool, error) {
	field, err := column(value, name)
	if err != nil {
		return "", false, err
	}
	if field.Kind() == reflect.Pointer {
		if field.IsNil() {
			return "", false, nil
		}
		field = field.Elem()
	}
	if field.Kind() == reflect.String {
		return field.String(), true, nil
	}
	if locale == "" {
		return fmt.Sprint(field.Interface()), true, nil
	}
	values, err := translations(field)
	if err != nil {
		return "", false, err
	}
	text, ok := values[locale]
	if !ok && fallback != "" {
		text, ok = values[fallback]
	}
	return text, ok, nil
}

func write[T any](value *T, name, locale, text string) error {
	field, err := column(value, name)
	if err != nil {
		return err
	}
	if locale != "" {
		values, err := translations(field)
		if err != nil {
			return err
		}
		values[locale] = text
		encoded, err := json.Marshal(values)
		if err != nil {
			return err
		}
		replacement := reflect.New(field.Type())
		if err := json.Unmarshal(encoded, replacement.Interface()); err != nil {
			return err
		}
		field.Set(replacement.Elem())
		return nil
	}
	if field.Kind() == reflect.Pointer && field.Type().Elem().Kind() == reflect.String {
		field.Set(reflect.New(field.Type().Elem()))
		field = field.Elem()
	}
	if field.Kind() != reflect.String {
		return fmt.Errorf("%w: destination %s must be string, *string or translated JSON", ErrInvalidOptions, name)
	}
	field.SetString(text)
	return nil
}

func applyValues[T any](value *T, values db.Values) error {
	for name, raw := range values {
		if strings.Contains(name, "->") {
			return fmt.Errorf("%w: update whole JSON columns in slug hooks", ErrInvalidOptions)
		}
		field, err := column(value, name)
		if err != nil {
			return err
		}
		if raw == nil {
			field.SetZero()
			continue
		}
		incoming := reflect.ValueOf(raw)
		if field.Kind() == reflect.Pointer && incoming.Type().AssignableTo(field.Type().Elem()) {
			pointer := reflect.New(field.Type().Elem())
			pointer.Elem().Set(incoming)
			incoming = pointer
		}
		if !incoming.Type().AssignableTo(field.Type()) {
			return fmt.Errorf("%w: update %s with %s, not %T", ErrInvalidOptions, name, field.Type(), raw)
		}
		field.Set(incoming)
	}
	return nil
}

func copyModel[T any](value T) T {
	result := reflect.New(reflect.TypeFor[T]()).Elem()
	result.Set(reflect.ValueOf(value))
	for _, f := range db.Fields(reflect.TypeFor[T]()) {
		field := result
		for i, index := range f.Index {
			if i > 0 && field.Kind() == reflect.Pointer {
				copied := reflect.New(field.Type().Elem())
				if !field.IsNil() {
					copied.Elem().Set(field.Elem())
				}
				field.Set(copied)
				field = copied.Elem()
			}
			field = field.Field(index)
		}
		field.Set(clone(field))
	}
	return result.Interface().(T)
}

// clone detaches database values without walking relationships or application-only fields.
func clone(v reflect.Value) reflect.Value {
	switch v.Kind() {
	case reflect.Pointer:
		if v.IsNil() {
			return v
		}
		result := reflect.New(v.Type().Elem())
		result.Elem().Set(clone(v.Elem()))
		return result
	case reflect.Struct:
		result := reflect.New(v.Type()).Elem()
		result.Set(v)
		for i := 0; i < v.NumField(); i++ {
			if result.Field(i).CanSet() && v.Type().Field(i).IsExported() {
				result.Field(i).Set(clone(v.Field(i)))
			}
		}
		return result
	case reflect.Map:
		if v.IsNil() {
			return v
		}
		result := reflect.MakeMapWithSize(v.Type(), v.Len())
		for iterator := v.MapRange(); iterator.Next(); {
			result.SetMapIndex(iterator.Key(), clone(iterator.Value()))
		}
		return result
	case reflect.Slice:
		if v.IsNil() {
			return v
		}
		result := reflect.MakeSlice(v.Type(), v.Len(), v.Len())
		for i := 0; i < v.Len(); i++ {
			result.Index(i).Set(clone(v.Index(i)))
		}
		return result
	default:
		return v
	}
}

func (s *Slugs[T]) locales() ([]string, error) {
	o := s.options
	if !o.Translatable && len(o.Locales) == 0 {
		return []string{""}, nil
	}
	locales := slices.Clone(o.Locales)
	if len(locales) == 0 {
		for _, name := range o.From {
			field, err := column(s.value, name)
			if err != nil {
				return nil, err
			}
			if field.Kind() == reflect.String || field.Kind() == reflect.Pointer && field.Type().Elem().Kind() == reflect.String {
				continue
			}
			values, err := translations(field)
			if err != nil {
				return nil, err
			}
			for locale := range values {
				locales = append(locales, locale)
			}
		}
	}
	slices.Sort(locales)
	locales = slices.Compact(locales)
	for _, locale := range locales {
		if locale == "" || strings.ContainsAny(locale, ".>[]'\" ") {
			return nil, fmt.Errorf("%w: invalid locale %q", ErrInvalidOptions, locale)
		}
	}
	return locales, nil
}
