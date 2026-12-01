package retry

import (
	"context"
	"fmt"
	"testing"
	"time"
)

func TestDoSuccess(t *testing.T) {
	result, err := Do(func() (string, error) {
		return "ok", nil
	})

	if err != nil || result != "ok" {
		t.Errorf("expected 'ok', got %q (err: %v)", result, err)
	}
}

func TestDoRetryThenSuccess(t *testing.T) {
	attempt := 0
	result, err := Do(func() (int, error) {
		attempt++
		if attempt < 3 {
			return 0, fmt.Errorf("fail %d", attempt)
		}
		return 42, nil
	}, MaxAttempts(5), InitialDelay(time.Millisecond), WithJitter(false))

	if err != nil || result != 42 {
		t.Errorf("expected 42, got %d (err: %v)", result, err)
	}
	if attempt != 3 {
		t.Errorf("expected 3 attempts, got %d", attempt)
	}
}

func TestDoExhausted(t *testing.T) {
	_, err := Do(func() (int, error) {
		return 0, fmt.Errorf("always fail")
	}, MaxAttempts(3), InitialDelay(time.Millisecond), WithJitter(false))

	if err == nil {
		t.Error("expected error after exhausted retries")
	}
	if !IsRetryError(err) {
		t.Errorf("expected RetryError, got %T", err)
	}
}

func TestDoRetryIf(t *testing.T) {
	attempt := 0
	_, err := Do(func() (int, error) {
		attempt++
		return 0, fmt.Errorf("permanent error")
	}, MaxAttempts(5), RetryIf(func(err error) bool {
		return false
	}))

	if attempt != 1 {
		t.Errorf("should only try once with RetryIf returning false, got %d", attempt)
	}
	if err == nil {
		t.Error("expected error")
	}
}

func TestDoOnRetry(t *testing.T) {
	var retried int
	Do(func() (int, error) {
		return 0, fmt.Errorf("fail")
	}, MaxAttempts(3), InitialDelay(time.Millisecond), WithJitter(false),
		OnRetry(func(a int, err error, d time.Duration) {
			retried++
		}),
	)

	if retried != 2 {
		t.Errorf("expected 2 OnRetry calls, got %d", retried)
	}
}

func TestDoContextCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := Do(func() (int, error) {
		return 0, fmt.Errorf("fail")
	}, MaxAttempts(10), WithContext(ctx))

	if err != context.Canceled {
		t.Errorf("expected context.Canceled, got %v", err)
	}
}

func TestDoSimple(t *testing.T) {
	attempt := 0
	err := DoSimple(func() error {
		attempt++
		if attempt < 2 {
			return fmt.Errorf("fail")
		}
		return nil
	}, MaxAttempts(3), InitialDelay(time.Millisecond), WithJitter(false))

	if err != nil {
		t.Errorf("expected nil, got %v", err)
	}
}

func TestCalculateBackoffAndSleepContext(t *testing.T) {
	cfg := BackoffConfig{
		InitialDelay: 10 * time.Millisecond,
		MaxDelay:     25 * time.Millisecond,
		Multiplier:   2.0,
		Jitter:       false,
	}
	if got := CalculateBackoff(cfg, 0); got != 10*time.Millisecond {
		t.Fatalf("attempt 0 = %v; want 10ms", got)
	}
	if got := CalculateBackoff(cfg, 1); got != 20*time.Millisecond {
		t.Fatalf("attempt 1 = %v; want 20ms", got)
	}
	if got := CalculateBackoff(cfg, 2); got != 25*time.Millisecond {
		t.Fatalf("attempt 2 = %v; want 25ms (capped)", got)
	}

	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(10 * time.Millisecond)
		cancel()
	}()
	start := time.Now()
	err := SleepContext(ctx, 2*time.Second)
	if err != context.Canceled {
		t.Fatalf("SleepContext err = %v; want context.Canceled", err)
	}
	if time.Since(start) > 500*time.Millisecond {
		t.Fatalf("SleepContext took too long to abort: %v", time.Since(start))
	}
}
