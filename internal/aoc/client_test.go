package aoc

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFetchInput(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/2024/day/1/input" {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		if got := r.Header.Get("Cookie"); got != "session=secret" {
			t.Errorf("unexpected cookie %q", got)
		}
		if got := r.Header.Get("User-Agent"); got == "" {
			t.Error("missing user agent")
		}
		_, _ = w.Write([]byte("puzzle input\n"))
	}))
	defer server.Close()

	client := New("session=secret")
	client.BaseURL = server.URL
	body, err := client.FetchInput(context.Background(), 2024, 1)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != "puzzle input\n" {
		t.Fatalf("unexpected body %q", body)
	}
}

func TestFetchInputStatusErrors(t *testing.T) {
	tests := []struct {
		name   string
		status int
		body   string
		want   string
	}{
		{"invalid session", http.StatusBadRequest, "", "invalid"},
		{"not unlocked", http.StatusNotFound, "", "not unlocked"},
		{"rate limited", http.StatusTooManyRequests, "", "rate limited"},
		{"html", http.StatusOK, "<!DOCTYPE html><html></html>", "appears invalid"},
		{"empty", http.StatusOK, "", "empty"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(tt.body))
			}))
			defer server.Close()
			client := New("secret")
			client.BaseURL = server.URL
			_, err := client.FetchInput(context.Background(), 2024, 1)
			if err == nil {
				t.Fatal("expected an error")
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("got %q, want it to contain %q", err, tt.want)
			}
		})
	}
}

func TestCleanSession(t *testing.T) {
	if got := CleanSession("  session=abc  "); got != "abc" {
		t.Fatalf("got %q", got)
	}
	if got := CleanSession("abc"); got != "abc" {
		t.Fatalf("got %q", got)
	}
}
