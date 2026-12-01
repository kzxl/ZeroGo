package validate

import (
	"fmt"
	"reflect"
	"strings"
)

type parsedRule struct {
	name  string
	param string
}

// parseTag splits "required,min=3,max=100" into individual rules.
func parseTag(tag string) []parsedRule {
	parts := strings.Split(tag, ",")
	rules := make([]parsedRule, 0, len(parts))

	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		name, param, _ := strings.Cut(part, "=")
		rules = append(rules, parsedRule{
			name:  strings.TrimSpace(name),
			param: strings.TrimSpace(param),
		})
	}

	return rules
}

// getFieldName returns the field name, preferring the json tag.
func getFieldName(field reflect.StructField) string {
	jsonTag := field.Tag.Get("json")
	if jsonTag != "" && jsonTag != "-" {
		name, _, _ := strings.Cut(jsonTag, ",")
		if name != "" {
			return name
		}
	}
	return field.Name
}

// safeValue extracts a safe-to-log value from a reflect.Value.
func safeValue(v reflect.Value) any {
	if !v.IsValid() {
		return nil
	}
	switch v.Kind() {
	case reflect.String:
		s := v.String()
		if len(s) > 100 {
			return s[:100] + "..."
		}
		return s
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int()
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return v.Uint()
	case reflect.Float32, reflect.Float64:
		return v.Float()
	case reflect.Bool:
		return v.Bool()
	case reflect.Slice, reflect.Array:
		return fmt.Sprintf("[%d items]", v.Len())
	default:
		return fmt.Sprintf("%v", v.Interface())
	}
}
