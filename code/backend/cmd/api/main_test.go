package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func get(h http.Handler, target string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, nil))
	return rec
}

func TestHealthzFollowsTheDatabase(t *testing.T) {
	up := handler(func(context.Context) error { return nil }, nil, nil)
	if rec := get(up, "/healthz"); rec.Code != http.StatusOK {
		t.Fatalf("healthy database: got %d", rec.Code)
	}
	down := handler(func(context.Context) error { return errors.New("down") }, nil, nil)
	if rec := get(down, "/healthz"); rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("unreachable database: got %d", rec.Code)
	}
}

func TestAClimbingPathIsNotFound(t *testing.T) {
	h := handler(func(context.Context) error { return nil }, nil, nil)
	if rec := get(h, "/v1/files/..%2Fsecret"); rec.Code != http.StatusNotFound {
		t.Fatalf("got %d", rec.Code)
	}
}

func TestPortFallsBackToAppPortThen8080(t *testing.T) {
	t.Setenv("PORT", "")
	t.Setenv("APP_PORT", "")
	if got := port(); got != "8080" {
		t.Fatalf("default: %s", got)
	}
	t.Setenv("APP_PORT", "9000")
	if got := port(); got != "9000" {
		t.Fatalf("APP_PORT: %s", got)
	}
	t.Setenv("PORT", "7000")
	if got := port(); got != "7000" {
		t.Fatalf("PORT: %s", got)
	}
}
