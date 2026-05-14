package exporter

import (
	"os"
	"path/filepath"
	"testing"
)

func TestExport_JSON(t *testing.T) {
	results := []map[string]interface{}{
		{"id": 1, "name": "Alice"},
	}

	tmpDir := t.TempDir()
	dest := filepath.Join(tmpDir, "output.json")

	err := Export(results, "json", dest)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	data, err := os.ReadFile(dest)
	if err != nil {
		t.Fatalf("Failed to read output file: %v", err)
	}

	expectedJSON := `[
  {
    "id": 1,
    "name": "Alice"
  }
]`
	if string(data) != expectedJSON {
		t.Errorf("Expected %s, got %s", expectedJSON, string(data))
	}
}

func TestExport_YAML(t *testing.T) {
	results := []map[string]interface{}{
		{"id": 1, "name": "Alice"},
	}

	tmpDir := t.TempDir()
	dest := filepath.Join(tmpDir, "output.yaml")

	err := Export(results, "yaml", dest)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	data, err := os.ReadFile(dest)
	if err != nil {
		t.Fatalf("Failed to read output file: %v", err)
	}

	expectedYAML := `- id: 1
  name: Alice
`
	if string(data) != expectedYAML {
		t.Errorf("Expected %s, got %s", expectedYAML, string(data))
	}
}

func TestExport_UnsupportedFormat(t *testing.T) {
	err := Export(nil, "invalid_format", "dummy.txt")
	if err == nil {
		t.Fatal("Expected error for unsupported format, got nil")
	}
}
