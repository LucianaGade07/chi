package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestTimeout(t *testing.T) {
	t.Parallel()

	r := httptest.NewRequest("GET", "/", nil)

	t.Run("timeout", func(t *testing.T) {
		w := httptest.NewRecorder()
		h := Timeout(5 * time.Millisecond)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			time.Sleep(10 * time.Millisecond)
		}))
		h.ServeHTTP(w, r)

		if w.Code != http.StatusGatewayTimeout {
			t.Errorf("expected status code %d, got %d", http.StatusGatewayTimeout, w.Code)
		}
	})

	t.Run("no timeout", func(t *testing.T) {
		w := httptest.NewRecorder()
		h := Timeout(10 * time.Millisecond)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte("hello"))
		}))
		h.ServeHTTP(w, r)

		if w.Code != http.StatusOK {
			t.Errorf("expected status code %d, got %d", http.StatusOK, w.Code)
		}
		if w.Body.String() != "hello" {
			t.Errorf("expected body %q, got %q", "hello", w.Body.String())
		}
	})

	t.Run("timeout after write header", func(t *testing.T) {
		w := httptest.NewRecorder()
		h := Timeout(10 * time.Millisecond)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			time.Sleep(50 * time.Millisecond)
		}))
		h.ServeHTTP(w, r)

		if w.Code != http.StatusOK {
			t.Errorf("expected status code %d, got %d", http.StatusOK, w.Code)
		}
	})

	t.Run("parent context cancellation", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		req := httptest.NewRequest("GET", "/", nil).WithContext(ctx)
		w := httptest.NewRecorder()

		h := Timeout(50 * time.Millisecond)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			select {
			case <-r.Context().Done():
				// Success: cancellation propagated
			case <-time.After(100 * time.Millisecond):
				t.Error("Context cancellation was lost in the middleware chain")
			}
		}))

		cancel()
		h.ServeHTTP(w, req)

		if w.Code == http.StatusGatewayTimeout {
			t.Errorf("expected status code to not be %d on parent context cancellation", http.StatusGatewayTimeout)
		}
	})
}