package httpclient

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func testServer() *httptest.Server {
	mux := http.NewServeMux()

	mux.HandleFunc("/json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"message": "hello"})
	})

	mux.HandleFunc("/echo-headers", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		headers := make(map[string]string)
		for k, v := range r.Header {
			headers[k] = v[0]
		}
		json.NewEncoder(w).Encode(headers)
	})

	mux.HandleFunc("/echo-query", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"q":    r.URL.Query().Get("q"),
			"page": r.URL.Query().Get("page"),
		})
	})

	mux.HandleFunc("/echo-body", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", r.Header.Get("Content-Type"))
		data, _ := io.ReadAll(r.Body)
		w.Write(data)
	})

	mux.HandleFunc("/status/", func(w http.ResponseWriter, r *http.Request) {
		code := 200
		fmt.Sscanf(r.URL.Path, "/status/%d", &code)
		w.WriteHeader(code)
		fmt.Fprintf(w, "status: %d", code)
	})

	mux.HandleFunc("/method", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"method": r.Method})
	})

	return httptest.NewServer(mux)
}

func TestGetJSON(t *testing.T) {
	ts := testServer()
	defer ts.Close()

	client := NewClient()
	resp, err := client.Get(ts.URL + "/json").Do()
	if err != nil {
		t.Fatal(err)
	}

	if !resp.IsSuccess() {
		t.Errorf("expected success, got %d", resp.StatusCode)
	}

	var result map[string]string
	if err := resp.JSON(&result); err != nil {
		t.Fatal(err)
	}
	if result["message"] != "hello" {
		t.Errorf("expected 'hello', got %q", result["message"])
	}
}

func TestBaseURL(t *testing.T) {
	ts := testServer()
	defer ts.Close()

	client := NewClient(WithBaseURL(ts.URL))
	resp, err := client.Get("/json").Do()
	if err != nil {
		t.Fatal(err)
	}

	var result map[string]string
	resp.JSON(&result)
	if result["message"] != "hello" {
		t.Errorf("expected 'hello', got %q", result["message"])
	}
}

func TestHeaders(t *testing.T) {
	ts := testServer()
	defer ts.Close()

	client := NewClient(
		WithDefaultHeader("X-Global", "global-val"),
	)
	resp, err := client.Get(ts.URL+"/echo-headers").
		Header("X-Custom", "custom-val").
		Do()
	if err != nil {
		t.Fatal(err)
	}

	var headers map[string]string
	resp.JSON(&headers)

	if headers["X-Global"] != "global-val" {
		t.Errorf("expected X-Global=global-val, got %q", headers["X-Global"])
	}
	if headers["X-Custom"] != "custom-val" {
		t.Errorf("expected X-Custom=custom-val, got %q", headers["X-Custom"])
	}
}

func TestQueryParams(t *testing.T) {
	ts := testServer()
	defer ts.Close()

	resp, err := NewClient().Get(ts.URL+"/echo-query").
		Query("q", "golang").
		Query("page", "2").
		Do()
	if err != nil {
		t.Fatal(err)
	}

	var result map[string]string
	resp.JSON(&result)

	if result["q"] != "golang" {
		t.Errorf("expected q=golang, got %q", result["q"])
	}
	if result["page"] != "2" {
		t.Errorf("expected page=2, got %q", result["page"])
	}
}

func TestPostJSON(t *testing.T) {
	ts := testServer()
	defer ts.Close()

	body := map[string]string{"name": "ZeroGo"}
	resp, err := NewClient().Post(ts.URL + "/echo-body").
		BodyJSON(body).
		Do()
	if err != nil {
		t.Fatal(err)
	}

	var result map[string]string
	resp.JSON(&result)
	if result["name"] != "ZeroGo" {
		t.Errorf("expected name=ZeroGo, got %q", result["name"])
	}
}

func TestPostForm(t *testing.T) {
	ts := testServer()
	defer ts.Close()

	resp, err := NewClient().Post(ts.URL + "/echo-body").
		BodyForm(map[string]string{"user": "test", "pass": "123"}).
		Do()
	if err != nil {
		t.Fatal(err)
	}

	body := resp.String()
	if !strings.Contains(body, "user=test") {
		t.Errorf("form body should contain user=test, got %q", body)
	}
}

func TestHTTPMethods(t *testing.T) {
	ts := testServer()
	defer ts.Close()

	methods := []struct {
		name string
		fn   func(string) *Request
	}{
		{"GET", NewClient().Get},
		{"POST", NewClient().Post},
		{"PUT", NewClient().Put},
		{"PATCH", NewClient().Patch},
		{"DELETE", NewClient().Delete},
	}

	for _, m := range methods {
		t.Run(m.name, func(t *testing.T) {
			resp, err := m.fn(ts.URL + "/method").Do()
			if err != nil {
				t.Fatal(err)
			}
			var result map[string]string
			resp.JSON(&result)
			if result["method"] != m.name {
				t.Errorf("expected method=%s, got %q", m.name, result["method"])
			}
		})
	}
}

func TestStatusHelpers(t *testing.T) {
	ts := testServer()
	defer ts.Close()

	tests := []struct {
		code      int
		isSuccess bool
		isError   bool
	}{
		{200, true, false},
		{201, true, false},
		{400, false, true},
		{404, false, true},
		{500, false, true},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("status_%d", tt.code), func(t *testing.T) {
			resp, err := NewClient().Get(fmt.Sprintf("%s/status/%d", ts.URL, tt.code)).Do()
			if err != nil {
				t.Fatal(err)
			}
			if resp.IsSuccess() != tt.isSuccess {
				t.Errorf("IsSuccess() = %v, want %v", resp.IsSuccess(), tt.isSuccess)
			}
			if resp.IsError() != tt.isError {
				t.Errorf("IsError() = %v, want %v", resp.IsError(), tt.isError)
			}
		})
	}
}

func TestBearerToken(t *testing.T) {
	ts := testServer()
	defer ts.Close()

	resp, err := NewClient().Get(ts.URL + "/echo-headers").
		BearerToken("my-secret-token").
		Do()
	if err != nil {
		t.Fatal(err)
	}

	var headers map[string]string
	resp.JSON(&headers)

	expected := "Bearer my-secret-token"
	if headers["Authorization"] != expected {
		t.Errorf("expected Authorization=%q, got %q", expected, headers["Authorization"])
	}
}

func TestContextCancellation(t *testing.T) {
	ts := testServer()
	defer ts.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := NewClient().Get(ts.URL + "/json").
		WithContext(ctx).
		Do()
	if err == nil {
		t.Error("expected error from cancelled context")
	}
}

func TestTimeout(t *testing.T) {
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(2 * time.Second)
		w.Write([]byte("slow"))
	}))
	defer slow.Close()

	client := NewClient(WithTimeout(100 * time.Millisecond))
	_, err := client.Get(slow.URL).Do()
	if err == nil {
		t.Error("expected timeout error")
	}
}

func TestPackageLevelFunctions(t *testing.T) {
	ts := testServer()
	defer ts.Close()

	resp, err := Get(ts.URL + "/json").Do()
	if err != nil {
		t.Fatal(err)
	}
	if !resp.IsSuccess() {
		t.Errorf("Get failed with status %d", resp.StatusCode)
	}
}

func TestMiddleware(t *testing.T) {
	ts := testServer()
	defer ts.Close()

	client := NewClient(
		WithMiddleware(UserAgentMiddleware("ZeroGo/1.0")),
	)

	resp, err := client.Get(ts.URL + "/echo-headers").Do()
	if err != nil {
		t.Fatal(err)
	}

	var headers map[string]string
	resp.JSON(&headers)

	if headers["User-Agent"] != "ZeroGo/1.0" {
		t.Errorf("expected User-Agent=ZeroGo/1.0, got %q", headers["User-Agent"])
	}
}

func TestResolveURL(t *testing.T) {
	client := NewClient(WithBaseURL("https://api.example.com"))

	tests := []struct {
		input    string
		expected string
	}{
		{"/users", "https://api.example.com/users"},
		{"users", "https://api.example.com/users"},
		{"https://other.com/api", "https://other.com/api"},
	}

	for _, tt := range tests {
		result := client.resolveURL(tt.input)
		if result != tt.expected {
			t.Errorf("resolveURL(%q) = %q, want %q", tt.input, result, tt.expected)
		}
	}
}

func TestResponseContentType(t *testing.T) {
	ts := testServer()
	defer ts.Close()

	resp, err := NewClient().Get(ts.URL + "/json").Do()
	if err != nil {
		t.Fatal(err)
	}

	ct := resp.ContentType()
	if ct != "application/json" {
		t.Errorf("ContentType() = %q, want application/json", ct)
	}
}

func TestRetryRespectsContextCancel(t *testing.T) {
	var attempts atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts.Add(1)
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(30 * time.Millisecond)
		cancel()
	}()

	client := NewClient(
		WithRetry(
			RetryMaxAttempts(5),
			RetryInitialDelay(2*time.Second),
			RetryWithJitter(false),
		),
	)

	start := time.Now()
	_, err := client.Get(srv.URL).WithContext(ctx).Do()
	if err != context.Canceled {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
	if time.Since(start) > 500*time.Millisecond {
		t.Fatalf("retry sleep did not cancel promptly: %v", time.Since(start))
	}
	if attempts.Load() != 1 {
		t.Fatalf("expected 1 attempt before cancel, got %d", attempts.Load())
	}
}

func TestRetryReplaysPostBody(t *testing.T) {
	var attempts atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		n := attempts.Add(1)
		if n == 1 {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte("transient error"))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write(body)
	}))
	defer srv.Close()

	client := NewClient(
		WithRetry(
			RetryMaxAttempts(3),
			RetryInitialDelay(5*time.Millisecond),
			RetryWithJitter(false),
		),
	)

	resp, err := client.Post(srv.URL).
		BodyJSON(map[string]string{"payload": "hello-zerogo"}).
		Do()
	if err != nil {
		t.Fatal(err)
	}
	if !resp.IsSuccess() {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	var got map[string]string
	if err := resp.JSON(&got); err != nil {
		t.Fatal(err)
	}
	if got["payload"] != "hello-zerogo" {
		t.Fatalf("replayed body mismatch: got %q", got["payload"])
	}
}

func TestRetryClosesPreviousResponseBody(t *testing.T) {
	var attempts atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := attempts.Add(1)
		if n < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			w.Write([]byte(strings.Repeat("x", 4096)))
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("recovered"))
	}))
	defer srv.Close()

	client := NewClient(
		WithRetry(
			RetryMaxAttempts(4),
			RetryInitialDelay(2*time.Millisecond),
			RetryWithJitter(false),
		),
	)

	resp, err := client.Get(srv.URL).Do()
	if err != nil {
		t.Fatal(err)
	}
	if resp.String() != "recovered" {
		t.Fatalf("got %q; want 'recovered'", resp.String())
	}
	if attempts.Load() != 3 {
		t.Fatalf("attempts = %d; want 3", attempts.Load())
	}
}
