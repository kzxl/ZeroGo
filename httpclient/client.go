package httpclient

import (
	"net/http"
	"strings"
	"time"
)

// Client is a fluent HTTP client with middleware support.
type Client struct {
	httpClient  *http.Client
	baseURL     string
	headers     http.Header
	middlewares []Middleware
	retryConfig *RetryConfig
}

// NewClient creates a new HTTP client.
func NewClient(opts ...ClientOption) *Client {
	c := &Client{
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		headers: make(http.Header),
	}

	for _, opt := range opts {
		opt(c)
	}

	return c
}

// ClientOption configures the Client.
type ClientOption func(*Client)

// WithBaseURL sets a base URL prefix for all requests.
func WithBaseURL(url string) ClientOption {
	return func(c *Client) { c.baseURL = url }
}

// WithTimeout sets the HTTP client timeout.
func WithTimeout(d time.Duration) ClientOption {
	return func(c *Client) { c.httpClient.Timeout = d }
}

// WithDefaultHeader sets a default header for all requests.
func WithDefaultHeader(key, value string) ClientOption {
	return func(c *Client) { c.headers.Set(key, value) }
}

// WithDefaultHeaders sets multiple default headers.
func WithDefaultHeaders(headers map[string]string) ClientOption {
	return func(c *Client) {
		for k, v := range headers {
			c.headers.Set(k, v)
		}
	}
}

// WithMiddleware adds a middleware to the client.
func WithMiddleware(m Middleware) ClientOption {
	return func(c *Client) { c.middlewares = append(c.middlewares, m) }
}

// WithRetry enables retry with the given options.
func WithRetry(opts ...RetryOption) ClientOption {
	return func(c *Client) {
		cfg := defaultRetryConfig()
		for _, opt := range opts {
			opt(cfg)
		}
		c.retryConfig = cfg
	}
}

// WithHTTPClient allows using a custom *http.Client.
func WithHTTPClient(hc *http.Client) ClientOption {
	return func(c *Client) { c.httpClient = hc }
}

// Get starts a GET request.
func (c *Client) Get(url string) *Request {
	return newRequest(c, http.MethodGet, c.resolveURL(url))
}

// Post starts a POST request.
func (c *Client) Post(url string) *Request {
	return newRequest(c, http.MethodPost, c.resolveURL(url))
}

// Put starts a PUT request.
func (c *Client) Put(url string) *Request {
	return newRequest(c, http.MethodPut, c.resolveURL(url))
}

// Patch starts a PATCH request.
func (c *Client) Patch(url string) *Request {
	return newRequest(c, http.MethodPatch, c.resolveURL(url))
}

// Delete starts a DELETE request.
func (c *Client) Delete(url string) *Request {
	return newRequest(c, http.MethodDelete, c.resolveURL(url))
}

// Head starts a HEAD request.
func (c *Client) Head(url string) *Request {
	return newRequest(c, http.MethodHead, c.resolveURL(url))
}

func (c *Client) resolveURL(rawURL string) string {
	if c.baseURL == "" {
		return rawURL
	}
	if strings.HasPrefix(rawURL, "http://") || strings.HasPrefix(rawURL, "https://") {
		return rawURL
	}
	base := strings.TrimRight(c.baseURL, "/")
	if rawURL != "" && rawURL[0] != '/' {
		rawURL = "/" + rawURL
	}
	return base + rawURL
}

func (c *Client) transport() RoundTripFunc {
	return func(req *http.Request) (*http.Response, error) {
		return c.httpClient.Do(req)
	}
}

var defaultClient = NewClient()

// Get performs a GET request using the default client.
func Get(url string) *Request {
	return defaultClient.Get(url)
}

// Post performs a POST request using the default client.
func Post(url string) *Request {
	return defaultClient.Post(url)
}

// Put performs a PUT request using the default client.
func Put(url string) *Request {
	return defaultClient.Put(url)
}

// Delete performs a DELETE request using the default client.
func Delete(url string) *Request {
	return defaultClient.Delete(url)
}
