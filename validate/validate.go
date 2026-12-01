package validate

import (
	"fmt"
	"reflect"
	"sync"
)

const tagName = "validate"

var (
	customRules   = make(map[string]RuleFunc)
	customRulesMu sync.RWMutex
)

// RegisterRule adds a custom validation rule.
func RegisterRule(name string, fn RuleFunc) {
	customRulesMu.Lock()
	defer customRulesMu.Unlock()
	customRules[name] = fn
}

// Validate validates a struct using its `validate` tags.
func Validate(v any) ValidationError {
	return validateValue(reflect.ValueOf(v), "")
}

func validateValue(v reflect.Value, prefix string) ValidationError {
	ve := ValidationError{}

	if v.Kind() == reflect.Ptr {
		if v.IsNil() {
			return ve
		}
		v = v.Elem()
	}

	if v.Kind() != reflect.Struct {
		return ve
	}

	t := v.Type()

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		fieldValue := v.Field(i)

		if !field.IsExported() {
			continue
		}

		fieldName := getFieldName(field)
		if prefix != "" {
			fieldName = prefix + "." + fieldName
		}

		tag := field.Tag.Get(tagName)
		if tag == "" || tag == "-" {
			if fieldValue.Kind() == reflect.Struct && field.Type != reflect.TypeOf(struct{}{}) {
				nested := validateValue(fieldValue, fieldName)
				ve.Errors = append(ve.Errors, nested.Errors...)
			}
			continue
		}

		rules := parseTag(tag)
		for _, rule := range rules {
			if msg := applyRule(rule.name, fieldValue, rule.param); msg != "" {
				ve.Errors = append(ve.Errors, FieldError{
					Field:   fieldName,
					Rule:    rule.name,
					Message: msg,
					Value:   safeValue(fieldValue),
				})
			}
		}

		actual := fieldValue
		if actual.Kind() == reflect.Ptr && !actual.IsNil() {
			actual = actual.Elem()
		}
		if actual.Kind() == reflect.Struct {
			nested := validateValue(actual, fieldName)
			ve.Errors = append(ve.Errors, nested.Errors...)
		}

		if fieldValue.Kind() == reflect.Slice {
			for j := 0; j < fieldValue.Len(); j++ {
				item := fieldValue.Index(j)
				if item.Kind() == reflect.Ptr && !item.IsNil() {
					item = item.Elem()
				}
				if item.Kind() == reflect.Struct {
					itemPrefix := fmt.Sprintf("%s[%d]", fieldName, j)
					nested := validateValue(item, itemPrefix)
					ve.Errors = append(ve.Errors, nested.Errors...)
				}
			}
		}
	}

	return ve
}

func applyRule(name string, value reflect.Value, param string) string {
	if fn, ok := builtinRules[name]; ok {
		return fn(value, param)
	}

	customRulesMu.RLock()
	fn, ok := customRules[name]
	customRulesMu.RUnlock()
	if ok {
		return fn(value, param)
	}

	return fmt.Sprintf("unknown validation rule: %s", name)
}
