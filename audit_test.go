package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestScoreFullHouse(t *testing.T) {
	headers := http.Header{}
	headers.Set("Strict-Transport-Security", "max-age=31536000")
	headers.Set("Content-Security-Policy", "default-src 'self'")
	headers.Set("X-Content-Type-Options", "nosniff")
	headers.Set("X-Frame-Options", "DENY")
	headers.Set("Referrer-Policy", "no-referrer")
	headers.Set("Permissions-Policy", "camera=()")
	headers.Set("Cross-Origin-Opener-Policy", "same-origin")
	rules := Rules()
	score, missing := Score(rules, headers)
	if score != MaxScore(rules) {
		t.Fatalf("score = %d, want %d", score, MaxScore(rules))
	}
	if len(missing) != 0 {
		t.Fatalf("missing = %v, want none", missing)
	}
}

func TestScoreRejectsWeakValues(t *testing.T) {
	headers := http.Header{}
	headers.Set("Content-Security-Policy", "default-src 'self' 'unsafe-inline'")
	headers.Set("X-Content-Type-Options", "sniff")
	headers.Set("X-Frame-Options", "ALLOWALL")
	_, missing := Score(Rules(), headers)
	if len(missing) != len(Rules()) {
		t.Fatalf("missing = %v, want every rule", missing)
	}
}

func TestAuditAgainstServer(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "SAMEORIGIN")
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()
	client := &http.Client{Timeout: 2 * time.Second}
	res := Audit(context.Background(), client, Rules(), srv.URL)
	if res.Err != "" {
		t.Fatalf("unexpected error: %s", res.Err)
	}
	if res.Score != 4 {
		t.Fatalf("score = %d, want 4", res.Score)
	}
	if res.Status != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", res.Status, http.StatusNoContent)
	}
}

func TestAuditMalformedURL(t *testing.T) {
	client := &http.Client{Timeout: time.Second}
	res := Audit(context.Background(), client, Rules(), "://nope")
	if res.Err == "" {
		t.Fatal("expected an error for a malformed URL")
	}
}
