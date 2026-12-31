package toon

import (
	"encoding/json"
	"math"
	"reflect"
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
