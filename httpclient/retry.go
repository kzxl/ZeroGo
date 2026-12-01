package httpclient

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"

	zretry "github.com/kzxl/ZeroGo/resilience/retry"
)

// RetryConfig holds HTTP retry settings.
type RetryConfig struct {
	MaxAttempts  int
	InitialDelay time.Duration
	MaxDelay     time.Duration
	Multiplier   float64
	Jitter       bool
	RetryIf      func(resp *http.Response, err error) bool
	OnRetry      func(attempt int, err error, delay time.Duration)
}

func defaultRetryConfig() *RetryConfig {
	return &RetryConfig{
		MaxAttempts:  3,
		InitialDelay: 100 * time.Millisecond,
		MaxDelay:     10 * time.Second,
		Multiplier:   2.0,
		Jitter:       true,
		RetryIf:      defaultRetryIf,
	}
}

func defaultRetryIf(resp *http.Response, err error) bool {
	if err != nil {
		return true
	}
	return resp.StatusCode >= 500 || resp.StatusCode == 429
}

// RetryOption configures retry behavior.
type RetryOption func(*RetryConfig)

// RetryMaxAttempts sets the maximum number of attempts.
func RetryMaxAttempts(n int) RetryOption {
	return func(c *RetryConfig) {
		if n > 0 {
			c.MaxAttempts = n
		}
	}
}

// RetryInitialDelay sets the initial delay before the first retry.
func RetryInitialDelay(d time.Duration) RetryOption {
	return func(c *RetryConfig) { c.InitialDelay = d }
}

// RetryMaxDelay sets the maximum delay between retries.
func RetryMaxDelay(d time.Duration) RetryOption {
	return func(c *RetryConfig) { c.MaxDelay = d }
}

// RetryMultiplier sets the backoff multiplier.
func RetryMultiplier(m float64) RetryOption {
	return func(c *RetryConfig) {
		if m > 0 {
			c.Multiplier = m
		}
	}
}

// RetryWithJitter enables/disables jitter on retry delays.
func RetryWithJitter(enabled bool) RetryOption {
	return func(c *RetryConfig) { c.Jitter = enabled }
}

// RetryIf sets a custom function to determine if a retry should happen.
func RetryIf(fn func(resp *http.Response, err error) bool) RetryOption {
	return func(c *RetryConfig) { c.RetryIf = fn }
}

// RetryOnRetry sets a callback invoked before each retry.
func RetryOnRetry(fn func(attempt int, err error, delay time.Duration)) RetryOption {
	return func(c *RetryConfig) { c.OnRetry = fn }
}

func executeWithRetry(ctx context.Context, cfg *RetryConfig, fn func() (*http.Response, error)) (*http.Response, error) {
	var lastErr error
	var lastResp *http.Response

	backoff := zretry.BackoffConfig{
		InitialDelay: cfg.InitialDelay,
		MaxDelay:     cfg.MaxDelay,
		Multiplier:   cfg.Multiplier,
		Jitter:       cfg.Jitter,
	}

	for attempt := 0; attempt < cfg.MaxAttempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		resp, err := fn()

		if attempt < cfg.MaxAttempts-1 && cfg.RetryIf(resp, err) {
			lastErr = err
			lastResp = resp

			// Drain and close previous response body to avoid connection leaks on retry.
			if resp != nil && resp.Body != nil {
				io.Copy(io.Discard, resp.Body)
				resp.Body.Close()
			}

			delay := zretry.CalculateBackoff(backoff, attempt)
			if cfg.OnRetry != nil {
				retryErr := err
				if retryErr == nil && resp != nil {
					retryErr = fmt.Errorf("HTTP %d", resp.StatusCode)
				}
				cfg.OnRetry(attempt+1, retryErr, delay)
			}

			if sleepErr := zretry.SleepContext(ctx, delay); sleepErr != nil {
				return nil, sleepErr
			}
			continue
		}

		return resp, err
	}

	if lastErr != nil {
		return lastResp, fmt.Errorf("after %d attempts: %w", cfg.MaxAttempts, lastErr)
	}
	return lastResp, fmt.Errorf("after %d attempts: HTTP %d", cfg.MaxAttempts, lastResp.StatusCode)
}
