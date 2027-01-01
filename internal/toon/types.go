package toon

import (
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"reflect"
	"slices"
	"strings"
)

// WrongType says which value in the JSON document data, made by ToJSON, has another type
// than its field in target, a pointer to a struct, and how to write it in TOON. It returns
// "" when there is none. The error of encoding/json shows names from the Go code instead,
// and does not say which of several sets it means.
func WrongType(data []byte, target any) string {
	var value any
	if json.Unmarshal(data, &value) != nil {
		return ""
	}
	return wrongType(value, reflect.TypeOf(target), "the file")
}

func wrongType(value any, want reflect.Type, place string) string {
	if value == nil {
		return "" // null is no value, in every field
	}
	number, isNumber := value.(float64)
	mistake := func(has string) string { return place + " is " + typeName(value) + ", but has to " + has }

	switch want.Kind() {
	case reflect.Pointer:
		return wrongType(value, want.Elem(), place)
	case reflect.String:
		switch value := value.(type) {
		case string:
			return ""
		case float64:
			return mistake(`be text: put it in double quotes, such as "100"`)
		case bool:
			return mistake(`be text: put it in double quotes, such as "true"`)
		case map[string]any:
			if len(value) == 0 { // what TOON reads when nothing follows the colon
				return place + ` has no value, but has to be text: write "" for an empty text`
			}
		}
		return mistake("be text")
	case reflect.Bool:
		if _, ok := value.(bool); !ok {
			return mistake("be true or false, without quotes")
		}
	case reflect.Int, reflect.Float64:
		has := "be a number"
		if want.Kind() == reflect.Int {
			has = "be a whole number"
		}
		switch {
		case value == "":
			return mistake(has + ": write null for no value")
		case !isNumber:
			return mistake(has + ": write it without quotes and unit")
		case want.Kind() == reflect.Int && number != math.Trunc(number):
			return place + " is a decimal, but has to " + has
		}
	case reflect.Slice:
		list, ok := value.([]any)
		if !ok {
			return mistake("be a list")
		}
		for i, item := range list {
			if problem := wrongType(item, want.Elem(), inList(i, place)); problem != "" {
				return problem
			}
		}
	case reflect.Struct:
		object, ok := value.(map[string]any)
		if !ok {
			return mistake("hold fields")
		}
		if place == "the file" {
			place = ""
		}
		for i := range want.NumField() {
			tag, _, _ := strings.Cut(want.Field(i).Tag.Get("json"), ",")
			for name, value := range object {
				if strings.EqualFold(name, tag) { // as encoding/json compares them
					if problem := wrongType(value, want.Field(i).Type, inObject(name, place)); problem != "" {
						return problem
					}
				}
			}
		}
	}
	return ""
}

// UnknownField says which name in value, a record as decoded from JSON, is not that of a
// field, and which names there are. place says where value is, such as "routine" in double
// quotes, and is empty for a whole file. The first of targets, structs or pointers to one,
// has the fields that are sent; the others have fields that are accepted too. UnknownField
// returns "" when every name is known.
func UnknownField(value any, place string, targets ...any) string {
	var types []reflect.Type
	for _, target := range targets {
		types = append(types, reflect.TypeOf(target))
	}
	return unknownField(value, place, types)
}

func unknownField(value any, place string, types []reflect.Type) string {
	switch value := value.(type) {
	case []any:
		for i, item := range value {
			if problem := unknownField(item, inList(i, place), types); problem != "" {
				return problem
			}
		}
	case map[string]any:
		for _, name := range slices.Sorted(maps.Keys(value)) {
			var fields []reflect.Type
			for _, t := range types {
				for i, known := range fieldNames(t) {
					if strings.EqualFold(name, known) { // as encoding/json compares them
						fields = append(fields, elem(t).Field(i).Type)
					}
				}
			}
			if fields == nil {
				return fmt.Sprintf("%s is not a field that hevycli knows. The fields there are: %s",
					inObject(name, place), strings.Join(fieldNames(types[0]), ", "))
			}
			if problem := unknownField(value[name], inObject(name, place), fields); problem != "" {
				return problem
			}
		}
	}
	return ""
}

// fieldNames returns the names in JSON of the fields of a struct, or of the structs that t
// points to or is a list of.
func fieldNames(t reflect.Type) []string {
	t = elem(t)
	if t.Kind() != reflect.Struct {
		return nil
	}
	names := make([]string, t.NumField())
	for i := range names {
		names[i], _, _ = strings.Cut(t.Field(i).Tag.Get("json"), ",")
	}
	return names
}

func elem(t reflect.Type) reflect.Type {
	for t.Kind() == reflect.Pointer || t.Kind() == reflect.Slice {
		t = t.Elem()
	}
	return t
}

func typeName(value any) string {
	switch value := value.(type) {
	case string:
		if value == "" {
			return "an empty text"
		}
		return "text"
	case float64:
		return "a number"
	case bool:
		return "true or false"
	case []any:
		return "a list"
	default:
		return "a group of fields"
	}
}
