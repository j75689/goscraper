package tests

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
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
				TaskID: "auto_detect_json",
				URL:    server.URL + "/test.json",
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

func TestE2E_TechNews(t *testing.T) {
	// Load the actual tech_news.yaml
	cfg, err := config.Load("./tech_news.yaml")
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	// Serve the local HTML file
	htmlContent, err := os.ReadFile("testdata/tech_news.html")
	if err != nil {
		t.Fatalf("Failed to read local html file: %v", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/tw/news", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(htmlContent)
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	// Override the URL to point to the local server
	for i := range cfg.Tasks {
		if cfg.Tasks[i].TaskID == "technews_news" {
			cfg.Tasks[i].URL = server.URL + "/tw/news"
		}
	}

	// Execute Scheduler
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	sched := scheduler.New(cfg)
	sched.Start(ctx)
	sched.Wait()

	results := sched.GetResults()
	if len(results) == 0 {
		t.Fatal("Expected results, got 0")
	}

	// Verify against snapshot
	expectedData, err := os.ReadFile("testdata/expected_tech_news.json")
	if err != nil {
		t.Fatalf("Failed to read expected snapshot: %v", err)
	}

	var expected []map[string]interface{}
	if err := json.Unmarshal(expectedData, &expected); err != nil {
		t.Fatalf("Failed to parse expected JSON: %v", err)
	}

	// Clean up dynamic metadata from results for comparison
	for _, res := range results {
		if meta, ok := res["_meta"].(map[string]interface{}); ok {
			delete(meta, "elapsed_ms")
			delete(meta, "timestamp")
		}
	}

	actualJSON, _ := json.Marshal(results)
	expectedJSON, _ := json.Marshal(expected)

	if string(actualJSON) != string(expectedJSON) {
		t.Errorf("Mismatch in snapshot comparison.\nExpected:\n%s\nGot:\n%s", string(expectedJSON), string(actualJSON))
	}
}

// runSnapshotTest is a shared helper that serves a local data file via httptest, runs the
// scheduler, strips dynamic _meta fields, and compares the output against a golden snapshot.
func runSnapshotTest(t *testing.T, configFile, dataFile, route, taskID, snapshotFile string) {
	t.Helper()

	cfg, err := config.Load(configFile)
	if err != nil {
		t.Fatalf("Failed to load config %s: %v", configFile, err)
	}

	data, err := os.ReadFile(dataFile)
	if err != nil {
		t.Fatalf("Failed to read data file %s: %v", dataFile, err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc(route, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(data)
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	for i := range cfg.Tasks {
		if cfg.Tasks[i].TaskID == taskID {
			cfg.Tasks[i].URL = server.URL + route
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	sched := scheduler.New(cfg)
	sched.Start(ctx)
	sched.Wait()

	results := sched.GetResults()
	if len(results) == 0 {
		t.Fatal("Expected results, got 0")
	}

	// Strip dynamic metadata fields before comparison
	for _, res := range results {
		if meta, ok := res["_meta"].(map[string]interface{}); ok {
			delete(meta, "elapsed_ms")
			delete(meta, "timestamp")
		}
	}

	expectedData, err := os.ReadFile(snapshotFile)
	if err != nil {
		t.Fatalf("Failed to read snapshot %s: %v", snapshotFile, err)
	}

	var expected []map[string]interface{}
	if err := json.Unmarshal(expectedData, &expected); err != nil {
		t.Fatalf("Failed to parse snapshot JSON: %v", err)
	}

	actualJSON, _ := json.Marshal(results)
	expectedJSON, _ := json.Marshal(expected)

	if string(actualJSON) != string(expectedJSON) {
		t.Errorf("Snapshot mismatch.\nExpected:\n%s\nGot:\n%s", string(expectedJSON), string(actualJSON))
	}
}

func TestE2E_TechAPI_JSON(t *testing.T) {
	runSnapshotTest(t,
		"tech_api_json.yaml",
		"testdata/tech_new.json",
		"/api/news",
		"tech_api_json",
		"testdata/expected_tech_api_json.json",
	)
}

func TestE2E_TechAPI_YAML(t *testing.T) {
	runSnapshotTest(t,
		"tech_api_yaml.yaml",
		"testdata/tech_new.yaml",
		"/api/news.yaml",
		"tech_api_yaml",
		"testdata/expected_tech_api_yaml.json",
	)
}

func TestE2E_TechAPI_XML(t *testing.T) {
	runSnapshotTest(t,
		"tech_api_xml.yaml",
		"testdata/tech_new.xml",
		"/api/news.xml",
		"tech_api_xml",
		"testdata/expected_tech_api_xml.json",
	)
}
