package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDisplayRouteRejectsNoToken(t *testing.T) {
	handler := newMux("test-secret-token", nil)
	req := httptest.NewRequest("GET", "/display/wrong-token", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
}

func TestDisplayRouteAcceptsValidToken(t *testing.T) {
	handler := newMux("test-secret-token", nil)
	req := httptest.NewRequest("GET", "/display/test-secret-token", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestDisplayRouteSetsSecurityHeaders(t *testing.T) {
	handler := newMux("test-secret-token", nil)
	req := httptest.NewRequest("GET", "/display/test-secret-token", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Header().Get("X-Robots-Tag") != "noindex, nofollow" {
		t.Errorf("expected noindex header, got %q", w.Header().Get("X-Robots-Tag"))
	}
	if w.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("expected no-store header, got %q", w.Header().Get("Cache-Control"))
	}
}
