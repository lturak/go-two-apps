package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandler(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()

	handler(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d", w.Code)
	}

	got := w.Body.String()
	want := "Hello, World from App1!\n"
	if got != want {
		t.Fatalf("unexpected body: got %q, want %q", got, want)
	}
}
