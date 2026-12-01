package httpclient

import (
	"fmt"
	"log"
	"net/http"
	"time"
)

// RoundTripFunc represents the core HTTP transport function.
type RoundTripFunc func(*http.Request) (*http.Response, error)

// Middleware wraps a RoundTripFunc to add behavior before/after the request.
type Middleware func(next RoundTripFunc) RoundTripFunc

// LoggingMiddleware logs request method, URL, status, and duration.
func LoggingMiddleware() Middleware {
	return func(next RoundTripFunc) RoundTripFunc {
		return func(req *http.Request) (*http.Response, error) {
			start := time.Now()
			resp, err := next(req)
			elapsed := time.Since(start)

			if err != nil {
				log.Printf("[ZeroGo/HTTP] %s %s → ERROR: %v (%s)", req.Method, req.URL, err, elapsed)
			} else {
				log.Printf("[ZeroGo/HTTP] %s %s → %d (%s)", req.Method, req.URL, resp.StatusCode, elapsed)
			}
			return resp, err
		}
	}
}

// HeaderMiddleware adds default headers to every request.
func HeaderMiddleware(headers map[string]string) Middleware {
	return func(next RoundTripFunc) RoundTripFunc {
		return func(req *http.Request) (*http.Response, error) {
			for k, v := range headers {
				if req.Header.Get(k) == "" {
					req.Header.Set(k, v)
				}
			}
			return next(req)
		}
	}
}

// UserAgentMiddleware sets the User-Agent header.
func UserAgentMiddleware(ua string) Middleware {
	return HeaderMiddleware(map[string]string{"User-Agent": ua})
}

// ErrorOnStatusMiddleware returns an error for responses with status >= threshold.
func ErrorOnStatusMiddleware(threshold int) Middleware {
	return func(next RoundTripFunc) RoundTripFunc {
		return func(req *http.Request) (*http.Response, error) {
			resp, err := next(req)
			if err != nil {
				return resp, err
			}
			if resp.StatusCode >= threshold {
				return resp, fmt.Errorf("HTTP %d: %s", resp.StatusCode, resp.Status)
			}
			return resp, nil
		}
	}
}
