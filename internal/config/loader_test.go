package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfig_Success(t *testing.T) {
	yamlContent := `
global:
  max_concurrency: 5
  headers:
    "Authorization": "Bearer token"
tasks:
  - task_id: "test_task"
    url: "https://example.com"
    parser_type: "json"
    fields:
      - name: "title"
        selector: "data.title"
`
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")
	err := os.WriteFile(configPath, []byte(yamlContent), 0644)
	if err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(configPath)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if cfg.Global.MaxConcurrency != 5 {
		t.Errorf("Expected MaxConcurrency 5, got %d", cfg.Global.MaxConcurrency)
	}
	if cfg.Global.Headers["Authorization"] != "Bearer token" {
		t.Errorf("Expected Header, got %s", cfg.Global.Headers["Authorization"])
	}
	if len(cfg.Tasks) != 1 {
		t.Fatalf("Expected 1 task, got %d", len(cfg.Tasks))
	}
	if cfg.Tasks[0].TaskID != "test_task" {
		t.Errorf("Expected TaskID test_task, got %s", cfg.Tasks[0].TaskID)
	}
}

func TestLoadConfig_FileNotFound(t *testing.T) {
	_, err := Load("non_existent_file.yaml")
	if err == nil {
		t.Fatal("Expected error for non-existent file, got nil")
	}
}

func TestLoadConfig_InvalidYAML(t *testing.T) {
	yamlContent := `
global:
  max_concurrency: [invalid array format
tasks:
  - task_id: "test"
`
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "invalid.yaml")
	_ = os.WriteFile(configPath, []byte(yamlContent), 0644)

	_, err := Load(configPath)
	if err == nil {
		t.Fatal("Expected error for invalid YAML, got nil")
	}
}
