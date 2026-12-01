package validate

import (
	"fmt"
	"reflect"
	"strings"
	"unicode"
)

func ruleAlpha(v reflect.Value, _ string) string {
	if v.Kind() != reflect.String {
		return ""
	}
	for _, r := range v.String() {
		if !unicode.IsLetter(r) {
			return "must contain only letters"
		}
	}
	return ""
}

func ruleAlphaNum(v reflect.Value, _ string) string {
	if v.Kind() != reflect.String {
		return ""
	}
	for _, r := range v.String() {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			return "must contain only letters and numbers"
		}
	}
	return ""
}

func ruleNumeric(v reflect.Value, _ string) string {
	if v.Kind() != reflect.String {
		return ""
	}
	for _, r := range v.String() {
		if !unicode.IsDigit(r) && r != '.' && r != '-' {
			return "must be numeric"
		}
	}
	return ""
}

func ruleLowercase(v reflect.Value, _ string) string {
	if v.Kind() != reflect.String {
		return ""
	}
	if v.String() != strings.ToLower(v.String()) {
		return "must be lowercase"
	}
	return ""
}

func ruleUppercase(v reflect.Value, _ string) string {
	if v.Kind() != reflect.String {
		return ""
	}
	if v.String() != strings.ToUpper(v.String()) {
		return "must be uppercase"
	}
	return ""
}

func ruleContains(v reflect.Value, param string) string {
	if v.Kind() != reflect.String {
		return ""
	}
	if !strings.Contains(v.String(), param) {
		return fmt.Sprintf("must contain '%s'", param)
	}
	return ""
}

func ruleStartsWith(v reflect.Value, param string) string {
	if v.Kind() != reflect.String {
		return ""
	}
	if !strings.HasPrefix(v.String(), param) {
		return fmt.Sprintf("must start with '%s'", param)
	}
	return ""
}

func ruleEndsWith(v reflect.Value, param string) string {
	if v.Kind() != reflect.String {
		return ""
	}
	if !strings.HasSuffix(v.String(), param) {
		return fmt.Sprintf("must end with '%s'", param)
	}
	return ""
}

func ruleOneOf(v reflect.Value, param string) string {
	if v.Kind() != reflect.String {
		return ""
	}
	options := strings.Split(param, " ")
	for _, opt := range options {
		if v.String() == opt {
			return ""
		}
	}
	return fmt.Sprintf("must be one of: %s", strings.Join(options, ", "))
}
