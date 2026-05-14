package downloader

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/j75689/goscraper/internal/config"
	"github.com/j75689/goscraper/internal/logger"
)

func TestDownloader_Success(t *testing.T) {
	_ = logger.Init(0) // Silent
	
	mux := http.NewServeMux()
	mux.HandleFunc("/api", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Global") != "1" {
			t.Errorf("Missing global header")
		}
		if r.Header.Get("X-Task") != "2" {
			t.Errorf("Missing task header")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success": true}`))
	})

	server := httptest.NewServer(mux)
	defer server.Close()

	d := New()
	task := config.TaskConfig{
		TaskID: "test",
		URL:    server.URL + "/api",
		Headers: map[string]string{
			"X-Task": "2",
		},
	}
	globalHeaders := map[string]string{
		"X-Global": "1",
	}

	body, contentType, err := d.Download(context.Background(), task, globalHeaders)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if contentType != "application/json" {
		t.Errorf("Expected application/json, got %s", contentType)
	}
	if string(body) != `{"success": true}` {
		t.Errorf("Unexpected body: %s", string(body))
	}
}

func TestDownloader_Timeout(t *testing.T) {
	_ = logger.Init(0)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
	}))
	defer server.Close()

	d := New()
	task := config.TaskConfig{URL: server.URL}
	
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	_, _, err := d.Download(ctx, task, nil)
	if err == nil {
		t.Fatal("Expected timeout error, got nil")
	}
}
