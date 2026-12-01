/*
Package validate provides struct validation using Go struct tags.
It supports 20+ built-in rules, nested struct validation, slice element
validation, custom rule registration, cached regex compilation, and JSON field
name support — all with zero external dependencies.

# Quick Start

	type User struct {
	    Name     string `json:"name"     validate:"required,min=3,max=50"`
	    Email    string `json:"email"    validate:"required,email"`
	    Age      int    `json:"age"      validate:"gte=0,lte=150"`
	    Password string `json:"password" validate:"required,min=8"`
	}

	errs := validate.Validate(User{Name: "Jo", Email: "bad"})
	if errs.HasErrors() {
	    for _, e := range errs.Errors {
	        fmt.Printf("%s: %s\n", e.Field, e.Message)
	    }
	}
*/
package validate
