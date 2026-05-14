package tests

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/j75689/goscraper/internal/config"
	"github.com/j75689/goscraper/internal/logger"
	"github.com/j75689/goscraper/internal/scheduler"
)

func TestIntegration_EndToEnd(t *testing.T) {
	_ = logger.Init(0) // Silent for tests

	// 1. Setup Mock Server
	mux := http.NewServeMux()
	
	// HTML Endpoint
	mux.HandleFunc("/test.html", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(`<html><body><h1>Hello World</h1><a href="/link">Click</a></body></html>`))
	})

	// JSON Endpoint
	mux.HandleFunc("/test.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data": {"status": "active", "id": 123}}`))
	})

	server := httptest.NewServer(mux)
	defer server.Close()

	// 2. Setup Configuration
	cfg := &config.Config{
		Global: config.GlobalConfig{
			MaxConcurrency: 2,
		},
		Tasks: []config.TaskConfig{
			{
				TaskID:     "html_task",
				URL:        server.URL + "/test.html",
				ParserType: "html",
				Fields: []config.FieldConfig{
					{Name: "title", Selector: "h1"},
					{Name: "link", Selector: "a", Attr: "href"},
				},
			},
			{
				TaskID:     "auto_detect_json",
				URL:        server.URL + "/test.json",
				// Intentional missing ParserType to test fallback logic
				Fields: []config.FieldConfig{
					{Name: "status", Selector: "data.status"},
					{Name: "id", Selector: "data.id"},
				},
			},
		},
	}

	// 3. Execute Scheduler
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	sched := scheduler.New(cfg)
	sched.Start(ctx)
	sched.Wait()

	// 4. Assert Results
	results := sched.GetResults()
	if len(results) != 2 {
		t.Fatalf("Expected 2 results, got %d", len(results))
	}

	// Helper to find result by task_id
	getResult := func(taskID string) map[string]interface{} {
		for _, r := range results {
			meta, ok := r["_meta"].(map[string]interface{})
			if !ok {
				continue
			}
			if meta["task_id"] == taskID {
				return r
			}
		}
		return nil
	}

	// Verify HTML Task
	htmlRes := getResult("html_task")
	if htmlRes == nil {
		t.Fatal("Missing result for html_task")
	}
	if htmlRes["title"] != "Hello World" {
		t.Errorf("Expected title 'Hello World', got %v", htmlRes["title"])
	}
	if htmlRes["link"] != "/link" {
		t.Errorf("Expected link '/link', got %v", htmlRes["link"])
	}

	// Verify Metadata
	htmlMeta := htmlRes["_meta"].(map[string]interface{})
	if htmlMeta["timestamp"] == "" {
		t.Error("Missing timestamp in metadata")
	}
	if _, ok := htmlMeta["elapsed_ms"].(int64); !ok {
		t.Error("Missing or invalid elapsed_ms in metadata")
	}

	// Verify JSON Auto-detect Task
	jsonRes := getResult("auto_detect_json")
	if jsonRes == nil {
		t.Fatal("Missing result for auto_detect_json")
	}
	if jsonRes["status"] != "active" {
		t.Errorf("Expected status 'active', got %v", jsonRes["status"])
	}
	// Note: gjson parses numbers as float64
	if jsonRes["id"] != float64(123) {
		t.Errorf("Expected id 123, got %T %v", jsonRes["id"], jsonRes["id"])
	}
}
