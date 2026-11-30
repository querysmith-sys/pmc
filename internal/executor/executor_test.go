package executor

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestExecutor(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.Header.Get("X-Test") != "yes" {
			t.Errorf("expected X-Test header, got %q", r.Header.Get("X-Test"))
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("failed to read request body: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`{"received":` + string(body) + `}`))
	}))
	defer server.Close()

	result, err := Executor(
		"POST",
		server.URL,
		strings.NewReader(`{"a":1}`),
		map[string]string{"Content-Type": "application/json", "X-Test": "yes"},
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.StatusCode != http.StatusCreated {
		t.Fatalf("unexpected status code: %d", result.StatusCode)
	}
	if result.Status != "201 Created" {
		t.Fatalf("unexpected status: %q", result.Status)
	}
	if result.Responsemethod != "POST" {
		t.Fatalf("unexpected method: %q", result.Responsemethod)
	}
	if result.Body != `{"received":{"a":1}}` {
		t.Fatalf("unexpected body: %s", result.Body)
	}
	if result.TimeTaken <= 0 {
		t.Fatalf("expected positive time taken, got %s", result.TimeTaken)
	}
}

func TestExecutorInvalidURL(t *testing.T) {
	if _, err := Executor("GET", "://bad-url", nil, nil); err == nil {
		t.Fatal("expected error for invalid URL")
	}
}

func TestExecutorConnectionError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	url := server.URL
	server.Close()

	if _, err := Executor("GET", url, nil, nil); err == nil {
		t.Fatal("expected connection error")
	}
}
