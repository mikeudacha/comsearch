package xkcd

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

func testLog() *slog.Logger {
	return slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError}))
}

func TestGet_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"num":        42,
			"img":        "http://example.com/42.png",
			"title":      "test title",
			"transcript": "test transcript",
			"alt":        "test alt",
		})
	}))
	defer srv.Close()

	client, err := NewClient(srv.URL, time.Second, testLog())
	if err != nil {
		t.Fatal(err)
	}
	info, err := client.Get(context.Background(), 42)
	if err != nil {
		t.Fatal(err)
	}
	if info.ID != 42 {
		t.Errorf("expected id 42, got %d", info.ID)
	}
	if info.URL != "http://example.com/42.png" {
		t.Errorf("expected URL http://example.com/42.png, got %s", info.URL)
	}
}

func TestGet_ServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	client, err := NewClient(srv.URL, time.Second, testLog())
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.Get(context.Background(), 42)
	if err == nil {
		t.Error("expected error for server error")
	}
}

func TestGet_NotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	client, err := NewClient(srv.URL, time.Second, testLog())
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.Get(context.Background(), 42)
	if err == nil {
		t.Error("expected error for not found")
	}
}

func TestLastID_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"num": 3000})
	}))
	defer srv.Close()

	client, err := NewClient(srv.URL, time.Second, testLog())
	if err != nil {
		t.Fatal(err)
	}
	id, err := client.LastID(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if id != 3000 {
		t.Errorf("expected 3000, got %d", id)
	}
}

func TestLastID_Error(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	client, err := NewClient(srv.URL, time.Second, testLog())
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.LastID(context.Background())
	if err == nil {
		t.Error("expected error")
	}
}

func TestNewClient(t *testing.T) {
	c, err := NewClient("http://example.com", time.Second, testLog())
	if err != nil {
		t.Fatal(err)
	}
	if c == nil {
		t.Fatal("expected non-nil client")
	}
}

func TestNewClient_EmptyURL(t *testing.T) {
	_, err := NewClient("", time.Second, testLog())
	if err == nil {
		t.Error("expected error for empty URL")
	}
}
