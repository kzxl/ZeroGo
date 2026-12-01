/*
Package httpclient provides a fluent, chainable HTTP client with middleware
support, context-aware retry with exponential backoff (via resilience/retry),
and convenient response parsing — built on top of Go's net/http with zero
external dependencies.

# Quick Start

	resp, err := httpclient.Get("https://api.example.com/users").Do()
	fmt.Println(resp.String())

	client := httpclient.NewClient(
	    httpclient.WithBaseURL("https://api.example.com"),
	    httpclient.WithTimeout(10 * time.Second),
	)

	resp, err := client.Get("/users").
	    BearerToken("my-token").
	    Query("page", "1").
	    Do()

	var users []User
	resp.JSON(&users)
*/
package httpclient
