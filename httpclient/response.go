package httpclient

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// Response wraps http.Response with convenience methods.
type Response struct {
	raw        *http.Response
	body       []byte
	bodyRead   bool
	StatusCode int
	Status     string
	Headers    http.Header
}

func newResponse(raw *http.Response) (*Response, error) {
	defer raw.Body.Close()

	body, err := io.ReadAll(raw.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response body: %w", err)
	}

	return &Response{
		raw:        raw,
		body:       body,
		bodyRead:   true,
		StatusCode: raw.StatusCode,
		Status:     raw.Status,
		Headers:    raw.Header,
	}, nil
}

// Bytes returns the raw response body.
func (r *Response) Bytes() []byte {
	return r.body
}

// String returns the response body as a string.
func (r *Response) String() string {
	return string(r.body)
}

// JSON unmarshals the response body into the given target.
func (r *Response) JSON(target any) error {
	return json.Unmarshal(r.body, target)
}

// IsSuccess returns true if status code is 2xx.
func (r *Response) IsSuccess() bool {
	return r.StatusCode >= 200 && r.StatusCode < 300
}

// IsError returns true if status code is >= 400.
func (r *Response) IsError() bool {
	return r.StatusCode >= 400
}

// Header returns a specific header value.
func (r *Response) Header(key string) string {
	return r.Headers.Get(key)
}

// ContentType returns the response Content-Type header.
func (r *Response) ContentType() string {
	ct := r.Headers.Get("Content-Type")
	if idx := strings.Index(ct, ";"); idx > 0 {
		return strings.TrimSpace(ct[:idx])
	}
	return ct
}
