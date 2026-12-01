package validate

import (
	"reflect"
	"strings"
	"testing"
)

type User struct {
	Name     string `json:"name" validate:"required,min=3,max=50"`
	Email    string `json:"email" validate:"required,email"`
	Age      int    `json:"age" validate:"gte=0,lte=150"`
	Password string `json:"password" validate:"required,min=8"`
}

type Address struct {
	Street string `json:"street" validate:"required"`
	City   string `json:"city" validate:"required"`
	ZIP    string `json:"zip" validate:"required,len=5,numeric"`
}

type Profile struct {
	User    User     `json:"user" validate:"required"`
	Address Address  `json:"address"`
	Tags    []string `json:"tags" validate:"min=1,max=5"`
	Role    string   `json:"role" validate:"oneof=admin user moderator"`
}

func TestValidStruct(t *testing.T) {
	u := User{
		Name:     "John Doe",
		Email:    "john@example.com",
		Age:      30,
		Password: "secretpass",
	}

	errs := Validate(u)
	if errs.HasErrors() {
		t.Errorf("expected no errors, got: %v", errs.Error())
	}
}

func TestRequired(t *testing.T) {
	u := User{}

	errs := Validate(u)
	if !errs.HasErrors() {
		t.Fatal("expected validation errors")
	}
	if !errs.HasField("name") {
		t.Error("expected error for name field")
	}
	if !errs.HasField("email") {
		t.Error("expected error for email field")
	}
	if !errs.HasField("password") {
		t.Error("expected error for password field")
	}
}

func TestMinMax(t *testing.T) {
	u := User{
		Name:     "Jo",
		Email:    "jo@example.com",
		Password: "short",
		Age:      30,
	}

	errs := Validate(u)
	if !errs.HasField("name") {
		t.Error("expected min error for name")
	}
	if !errs.HasField("password") {
		t.Error("expected min error for password")
	}
}

func TestEmail(t *testing.T) {
	tests := []struct {
		email string
		valid bool
	}{
		{"user@example.com", true},
		{"test.email+tag@domain.co", true},
		{"invalid", false},
		{"@missing.com", false},
		{"no@domain", false},
	}

	type E struct {
		Email string `validate:"email"`
	}

	for _, tt := range tests {
		errs := Validate(E{Email: tt.email})
		if tt.valid && errs.HasErrors() {
			t.Errorf("%q should be valid, got errors: %v", tt.email, errs.Error())
		}
		if !tt.valid && !errs.HasErrors() {
			t.Errorf("%q should be invalid", tt.email)
		}
	}
}

func TestURL(t *testing.T) {
	type U struct {
		URL string `validate:"url"`
	}

	if Validate(U{URL: "https://example.com"}).HasErrors() {
		t.Error("valid URL should pass")
	}
	if !Validate(U{URL: "not-a-url"}).HasErrors() {
		t.Error("invalid URL should fail")
	}
}

func TestIP(t *testing.T) {
	type I struct {
		IP string `validate:"ip"`
	}

	if Validate(I{IP: "192.168.1.1"}).HasErrors() {
		t.Error("valid IPv4 should pass")
	}
	if Validate(I{IP: "::1"}).HasErrors() {
		t.Error("valid IPv6 should pass")
	}
	if !Validate(I{IP: "999.999.999.999"}).HasErrors() {
		t.Error("invalid IP should fail")
	}
}

func TestNumericComparisons(t *testing.T) {
	type N struct {
		Value int `validate:"gt=0,lt=100"`
	}

	if Validate(N{Value: 50}).HasErrors() {
		t.Error("50 should be between 0 and 100")
	}
	if !Validate(N{Value: 0}).HasErrors() {
		t.Error("0 should fail gt=0")
	}
	if !Validate(N{Value: 100}).HasErrors() {
		t.Error("100 should fail lt=100")
	}
}

func TestStringValidators(t *testing.T) {
	type S struct {
		Alpha    string `validate:"alpha"`
		AlphaNum string `validate:"alphanum"`
		Lower    string `validate:"lowercase"`
		Upper    string `validate:"uppercase"`
	}

	valid := S{
		Alpha:    "Hello",
		AlphaNum: "Hello123",
		Lower:    "hello",
		Upper:    "HELLO",
	}
	if Validate(valid).HasErrors() {
		t.Error("all valid strings should pass")
	}

	invalid := S{
		Alpha:    "Hello123",
		AlphaNum: "Hello!@#",
		Lower:    "Hello",
		Upper:    "Hello",
	}
	errs := Validate(invalid)
	if !errs.HasField("Alpha") {
		t.Error("Alpha should fail")
	}
	if !errs.HasField("AlphaNum") {
		t.Error("AlphaNum should fail")
	}
	if !errs.HasField("Lower") {
		t.Error("Lower should fail")
	}
	if !errs.HasField("Upper") {
		t.Error("Upper should fail")
	}
}

func TestContainsStartsWithEndsWith(t *testing.T) {
	type S struct {
		Contains   string `validate:"contains=world"`
		StartsWith string `validate:"startswith=Hello"`
		EndsWith   string `validate:"endswith=!"`
	}

	valid := S{
		Contains:   "Hello world",
		StartsWith: "Hello there",
		EndsWith:   "Boom!",
	}
	if Validate(valid).HasErrors() {
		t.Error("valid strings should pass")
	}

	invalid := S{
		Contains:   "no match",
		StartsWith: "Goodbye",
		EndsWith:   "no bang",
	}
	if !Validate(invalid).HasErrors() {
		t.Error("invalid strings should fail")
	}
}

func TestOneOf(t *testing.T) {
	type R struct {
		Role string `validate:"oneof=admin user moderator"`
	}

	if Validate(R{Role: "admin"}).HasErrors() {
		t.Error("admin should pass")
	}
	if !Validate(R{Role: "superadmin"}).HasErrors() {
		t.Error("superadmin should fail")
	}
}

func TestRegex(t *testing.T) {
	type R struct {
		Phone string `validate:"regex=^\\d{3}-\\d{4}$"`
	}

	if Validate(R{Phone: "123-4567"}).HasErrors() {
		t.Error("valid phone should pass")
	}
	if !Validate(R{Phone: "bad"}).HasErrors() {
		t.Error("invalid phone should fail")
	}
}

func TestRegexCacheAndInvalidPattern(t *testing.T) {
	const pat = `^[A-Z]{2}-\d{3}$`
	re1, err := loadOrCompileRegex(pat)
	if err != nil {
		t.Fatal(err)
	}
	re2, err := loadOrCompileRegex(pat)
	if err != nil {
		t.Fatal(err)
	}
	if re1 != re2 {
		t.Fatal("expected cached *regexp.Regexp pointer to be reused")
	}

	type Bad struct {
		Code string `validate:"regex=[unclosed"`
	}
	errs := Validate(Bad{Code: "abc"})
	if !errs.HasErrors() || !strings.Contains(errs.Error(), "invalid regex pattern") {
		t.Fatalf("expected invalid regex pattern error, got: %v", errs.Error())
	}
}

func TestLen(t *testing.T) {
	type L struct {
		Code string `validate:"len=5"`
	}

	if Validate(L{Code: "12345"}).HasErrors() {
		t.Error("5-char code should pass")
	}
	if !Validate(L{Code: "123"}).HasErrors() {
		t.Error("3-char code should fail")
	}
}

func TestNestedStruct(t *testing.T) {
	p := Profile{
		User: User{
			Name:     "John",
			Email:    "john@example.com",
			Age:      30,
			Password: "longpassword",
		},
		Address: Address{
			Street: "",
			City:   "NYC",
			ZIP:    "1234",
		},
		Tags: []string{"go"},
		Role: "admin",
	}

	errs := Validate(p)
	if !errs.HasField("address.street") {
		t.Error("expected error for address.street")
	}
	if !errs.HasField("address.zip") {
		t.Error("expected error for address.zip")
	}
}

func TestSliceValidation(t *testing.T) {
	type Item struct {
		Name string `validate:"required"`
	}
	type List struct {
		Items []Item `validate:"min=1"`
	}

	l := List{
		Items: []Item{
			{Name: "ok"},
			{Name: ""},
		},
	}

	errs := Validate(l)
	if !errs.HasField("Items[1].Name") {
		t.Error("expected error for Items[1].Name")
	}
}

func TestCustomRule(t *testing.T) {
	RegisterRule("even", func(v reflect.Value, _ string) string {
		if v.Kind() == reflect.Int && v.Int()%2 != 0 {
			return "must be an even number"
		}
		return ""
	})

	type N struct {
		Value int `validate:"even"`
	}

	if Validate(N{Value: 4}).HasErrors() {
		t.Error("4 should be even")
	}
	if !Validate(N{Value: 3}).HasErrors() {
		t.Error("3 should fail even check")
	}
}

func TestErrorMap(t *testing.T) {
	u := User{}

	errs := Validate(u)
	m := errs.Map()

	if _, ok := m["name"]; !ok {
		t.Error("map should contain 'name' key")
	}
	if _, ok := m["email"]; !ok {
		t.Error("map should contain 'email' key")
	}
}

func TestSkipTag(t *testing.T) {
	type S struct {
		Internal string `validate:"-"`
		Normal   string `validate:"required"`
	}

	errs := Validate(S{Internal: "", Normal: ""})
	if errs.HasField("Internal") {
		t.Error("Internal with '-' tag should be skipped")
	}
	if !errs.HasField("Normal") {
		t.Error("Normal should be validated")
	}
}

func TestPointerField(t *testing.T) {
	type S struct {
		Name *string `validate:"required"`
	}

	errs := Validate(S{Name: nil})
	if !errs.HasField("Name") {
		t.Error("nil pointer should fail required")
	}
}

func TestDatetime(t *testing.T) {
	type D struct {
		Date string `validate:"datetime=2006-01-02"`
	}

	if Validate(D{Date: "2024-12-25"}).HasErrors() {
		t.Error("valid date should pass")
	}
	if !Validate(D{Date: "not-a-date"}).HasErrors() {
		t.Error("invalid date should fail")
	}
}
