package validate

import (
	"reflect"
	"strings"
)

// RuleFunc validates a field value and returns an error message if invalid.
// value is the field value, param is the rule parameter (e.g., "10" from "min=10").
type RuleFunc func(value reflect.Value, param string) string

var builtinRules = map[string]RuleFunc{
	"required":   ruleRequired,
	"min":        ruleMin,
	"max":        ruleMax,
	"len":        ruleLen,
	"email":      ruleEmail,
	"url":        ruleURL,
	"ip":         ruleIP,
	"alpha":      ruleAlpha,
	"alphanum":   ruleAlphaNum,
	"numeric":    ruleNumeric,
	"lowercase":  ruleLowercase,
	"uppercase":  ruleUppercase,
	"contains":   ruleContains,
	"startswith": ruleStartsWith,
	"endswith":   ruleEndsWith,
	"oneof":      ruleOneOf,
	"regex":      ruleRegex,
	"datetime":   ruleDatetime,
	"gt":         ruleGT,
	"gte":        ruleGTE,
	"lt":         ruleLT,
	"lte":        ruleLTE,
}

func ruleRequired(v reflect.Value, _ string) string {
	if isZero(v) {
		return "is required"
	}
	return ""
}

func isZero(v reflect.Value) bool {
	switch v.Kind() {
	case reflect.String:
		return strings.TrimSpace(v.String()) == ""
	case reflect.Bool:
		return false
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int() == 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return v.Uint() == 0
	case reflect.Float32, reflect.Float64:
		return v.Float() == 0
	case reflect.Slice, reflect.Map, reflect.Array:
		return v.Len() == 0
	case reflect.Ptr, reflect.Interface:
		return v.IsNil()
	default:
		return v.IsZero()
	}
}
