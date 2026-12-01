package validate

import (
	"fmt"
	"net"
	"net/url"
	"reflect"
	"regexp"
	"sync"
	"time"
)

var (
	emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	regexCache sync.Map // map[string]*regexp.Regexp
)

func loadOrCompileRegex(pattern string) (*regexp.Regexp, error) {
	if cached, ok := regexCache.Load(pattern); ok {
		return cached.(*regexp.Regexp), nil
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, err
	}
	actual, _ := regexCache.LoadOrStore(pattern, re)
	return actual.(*regexp.Regexp), nil
}

func ruleEmail(v reflect.Value, _ string) string {
	if v.Kind() != reflect.String {
		return ""
	}
	if !emailRegex.MatchString(v.String()) {
		return "must be a valid email address"
	}
	return ""
}

func ruleURL(v reflect.Value, _ string) string {
	if v.Kind() != reflect.String {
		return ""
	}
	u, err := url.ParseRequestURI(v.String())
	if err != nil || u.Scheme == "" || u.Host == "" {
		return "must be a valid URL"
	}
	return ""
}

func ruleIP(v reflect.Value, _ string) string {
	if v.Kind() != reflect.String {
		return ""
	}
	if net.ParseIP(v.String()) == nil {
		return "must be a valid IP address"
	}
	return ""
}

func ruleRegex(v reflect.Value, param string) string {
	if v.Kind() != reflect.String {
		return ""
	}
	re, err := loadOrCompileRegex(param)
	if err != nil {
		return fmt.Sprintf("invalid regex pattern: %s", param)
	}
	if !re.MatchString(v.String()) {
		return fmt.Sprintf("must match pattern: %s", param)
	}
	return ""
}

func ruleDatetime(v reflect.Value, param string) string {
	if v.Kind() != reflect.String {
		return ""
	}
	layout := param
	if layout == "" {
		layout = time.RFC3339
	}
	if _, err := time.Parse(layout, v.String()); err != nil {
		return fmt.Sprintf("must be a valid datetime (%s)", layout)
	}
	return ""
}
