package httpclient

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// Request represents an HTTP request being built.
type Request struct {
	client    *Client
	method    string
	url       string
	headers   http.Header
	queries   url.Values
	body      io.Reader
	bodyBytes []byte
	bodyErr   error
	ctx       context.Context
}

func newRequest(c *Client, method, rawURL string) *Request {
	return &Request{
		client:  c,
		method:  method,
		url:     rawURL,
		headers: make(http.Header),
		queries: make(url.Values),
		ctx:     context.Background(),
	}
}

// Header sets a request header.
func (r *Request) Header(key, value string) *Request {
	r.headers.Set(key, value)
	return r
}

// Headers sets multiple request headers.
func (r *Request) Headers(headers map[string]string) *Request {
	for k, v := range headers {
		r.headers.Set(k, v)
	}
	return r
}

// BearerToken sets the Authorization header with a Bearer token.
func (r *Request) BearerToken(token string) *Request {
	r.headers.Set("Authorization", "Bearer "+token)
	return r
}

// BasicAuth sets the Authorization header with Basic auth.
func (r *Request) BasicAuth(username, password string) *Request {
	encoded := base64.StdEncoding.EncodeToString([]byte(username + ":" + password))
	r.headers.Set("Authorization", "Basic "+encoded)
	return r
}

// Query adds a query parameter.
func (r *Request) Query(key, value string) *Request {
	r.queries.Add(key, value)
	return r
}

// Queries adds multiple query parameters.
func (r *Request) Queries(params map[string]string) *Request {
	for k, v := range params {
		r.queries.Add(k, v)
	}
	return r
}

// Body sets the request body from a reader.
func (r *Request) Body(reader io.Reader) *Request {
	r.body = reader
	r.bodyBytes = nil
	r.bodyErr = nil
	return r
}

// BodyString sets the request body from a string (replayable across retries).
func (r *Request) BodyString(s string) *Request {
	r.bodyBytes = []byte(s)
	r.body = nil
	r.bodyErr = nil
	return r
}

// BodyJSON sets the request body as JSON (replayable across retries) and sets Content-Type.
func (r *Request) BodyJSON(v any) *Request {
	data, err := json.Marshal(v)
	if err != nil {
		r.bodyErr = fmt.Errorf("marshaling JSON body: %w", err)
		r.bodyBytes = nil
		r.body = nil
		return r
	}
	r.bodyBytes = data
	r.body = nil
	r.bodyErr = nil
	if r.headers.Get("Content-Type") == "" {
		r.headers.Set("Content-Type", "application/json")
	}
	return r
}

// BodyForm sets the request body as URL-encoded form data (replayable across retries).
func (r *Request) BodyForm(data map[string]string) *Request {
	form := url.Values{}
	for k, v := range data {
		form.Set(k, v)
	}
	r.bodyBytes = []byte(form.Encode())
	r.body = nil
	r.bodyErr = nil
	if r.headers.Get("Content-Type") == "" {
		r.headers.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	return r
}

// WithContext sets the context for the request.
func (r *Request) WithContext(ctx context.Context) *Request {
	if ctx != nil {
		r.ctx = ctx
	}
	return r
}

func (r *Request) buildHTTPRequest(reqURL string) (*http.Request, error) {
	body := r.body
	if r.bodyBytes != nil {
		body = bytes.NewReader(r.bodyBytes)
	}

	req, err := http.NewRequestWithContext(r.ctx, r.method, reqURL, body)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	for k, vals := range r.client.headers {
		for _, v := range vals {
			req.Header.Set(k, v)
		}
	}
	for k, vals := range r.headers {
		for _, v := range vals {
			req.Header.Set(k, v)
		}
	}
	return req, nil
}

// Do executes the request and returns the response.
func (r *Request) Do() (*Response, error) {
	if r.bodyErr != nil {
		return nil, r.bodyErr
	}

	reqURL := r.url
	if len(r.queries) > 0 {
		if strings.Contains(reqURL, "?") {
			reqURL += "&" + r.queries.Encode()
		} else {
			reqURL += "?" + r.queries.Encode()
		}
	}

	handler := r.client.transport()
	for i := len(r.client.middlewares) - 1; i >= 0; i-- {
		handler = r.client.middlewares[i](handler)
	}

	var resp *http.Response
	var err error
	if r.client.retryConfig != nil {
		resp, err = executeWithRetry(r.ctx, r.client.retryConfig, func() (*http.Response, error) {
			req, buildErr := r.buildHTTPRequest(reqURL)
			if buildErr != nil {
				return nil, buildErr
			}
			return handler(req)
		})
	} else {
		var req *http.Request
		req, err = r.buildHTTPRequest(reqURL)
		if err == nil {
			resp, err = handler(req)
		}
	}

	if err != nil {
		if resp != nil && resp.Body != nil {
			io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
		}
		return nil, err
	}

	return newResponse(resp)
}
