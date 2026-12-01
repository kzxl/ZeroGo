package validate

import (
	"fmt"
	"reflect"
	"strconv"
)

func ruleMin(v reflect.Value, param string) string {
	n, err := strconv.ParseFloat(param, 64)
	if err != nil {
		return fmt.Sprintf("invalid min parameter: %s", param)
	}

	switch v.Kind() {
	case reflect.String:
		if float64(len(v.String())) < n {
			return fmt.Sprintf("must be at least %s characters", param)
		}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if float64(v.Int()) < n {
			return fmt.Sprintf("must be at least %s", param)
		}
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		if float64(v.Uint()) < n {
			return fmt.Sprintf("must be at least %s", param)
		}
	case reflect.Float32, reflect.Float64:
		if v.Float() < n {
			return fmt.Sprintf("must be at least %s", param)
		}
	case reflect.Slice, reflect.Map, reflect.Array:
		if float64(v.Len()) < n {
			return fmt.Sprintf("must have at least %s items", param)
		}
	}
	return ""
}

func ruleMax(v reflect.Value, param string) string {
	n, err := strconv.ParseFloat(param, 64)
	if err != nil {
		return fmt.Sprintf("invalid max parameter: %s", param)
	}

	switch v.Kind() {
	case reflect.String:
		if float64(len(v.String())) > n {
			return fmt.Sprintf("must be at most %s characters", param)
		}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if float64(v.Int()) > n {
			return fmt.Sprintf("must be at most %s", param)
		}
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		if float64(v.Uint()) > n {
			return fmt.Sprintf("must be at most %s", param)
		}
	case reflect.Float32, reflect.Float64:
		if v.Float() > n {
			return fmt.Sprintf("must be at most %s", param)
		}
	case reflect.Slice, reflect.Map, reflect.Array:
		if float64(v.Len()) > n {
			return fmt.Sprintf("must have at most %s items", param)
		}
	}
	return ""
}

func ruleLen(v reflect.Value, param string) string {
	n, _ := strconv.Atoi(param)
	switch v.Kind() {
	case reflect.String:
		if len(v.String()) != n {
			return fmt.Sprintf("must be exactly %s characters", param)
		}
	case reflect.Slice, reflect.Map, reflect.Array:
		if v.Len() != n {
			return fmt.Sprintf("must have exactly %s items", param)
		}
	}
	return ""
}

func ruleGT(v reflect.Value, param string) string {
	return compareNumeric(v, param, ">", func(a, b float64) bool { return a > b })
}

func ruleGTE(v reflect.Value, param string) string {
	return compareNumeric(v, param, ">=", func(a, b float64) bool { return a >= b })
}

func ruleLT(v reflect.Value, param string) string {
	return compareNumeric(v, param, "<", func(a, b float64) bool { return a < b })
}

func ruleLTE(v reflect.Value, param string) string {
	return compareNumeric(v, param, "<=", func(a, b float64) bool { return a <= b })
}

func compareNumeric(v reflect.Value, param, op string, cmp func(a, b float64) bool) string {
	n, err := strconv.ParseFloat(param, 64)
	if err != nil {
		return fmt.Sprintf("invalid parameter: %s", param)
	}

	var val float64
	switch v.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		val = float64(v.Int())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		val = float64(v.Uint())
	case reflect.Float32, reflect.Float64:
		val = v.Float()
	default:
		return ""
	}

	if !cmp(val, n) {
		return fmt.Sprintf("must be %s %s", op, param)
	}
	return ""
}
