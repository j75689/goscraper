package yaml

import (
	"testing"

	"github.com/j75689/goscraper/internal/config"
)

func TestYAMLResolver_Resolve(t *testing.T) {
	resolver := &YAMLResolver{}

	yamlBytes := []byte(`
server:
  port: 8080
  host: localhost
features:
  - logging
  - metrics
`)

	fields := []config.FieldConfig{
		{Name: "port", Selector: "server.port"},
		{Name: "host", Selector: "server.host"},
		{Name: "first_feature", Selector: "features.0"},
		{Name: "missing", Selector: "server.timeout"},
	}

	task := config.TaskConfig{Fields: fields}

	res, err := resolver.Resolve(yamlBytes, task)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if len(res) == 0 {
		t.Fatalf("Expected results, got 0")
	}

	item := res[0]

	if item["port"] != float64(8080) { // YAML/JSON numbers become float64
		t.Errorf("Expected 8080, got %v", item["port"])
	}
	if item["host"] != "localhost" {
		t.Errorf("Expected 'localhost', got %v", item["host"])
	}
	if item["first_feature"] != "logging" {
		t.Errorf("Expected 'logging', got %v", item["first_feature"])
	}
	if item["missing"] != nil {
		t.Errorf("Expected missing to be nil, got %v", item["missing"])
	}
}

func TestYAMLResolver_ResolveList(t *testing.T) {
	resolver := &YAMLResolver{}

	yamlBytes := []byte(`
products:
  - id: 1
    name: Apple
  - id: 2
    name: Banana
  - id: 3
    name: Cherry
`)

	task := config.TaskConfig{
		ListSelector: "products",
		Fields: []config.FieldConfig{
			{Name: "id", Selector: "id"},
			{Name: "name", Selector: "name"},
			{Name: "missing", Selector: "qty"},
		},
	}

	res, err := resolver.Resolve(yamlBytes, task)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if len(res) != 3 {
		t.Fatalf("Expected 3 items, got %d", len(res))
	}
	if res[0]["name"] != "Apple" {
		t.Errorf("Expected 'Apple', got %v", res[0]["name"])
	}
	if res[1]["name"] != "Banana" {
		t.Errorf("Expected 'Banana', got %v", res[1]["name"])
	}
	if res[2]["id"] != float64(3) {
		t.Errorf("Expected 3, got %v", res[2]["id"])
	}
	if res[0]["missing"] != nil {
		t.Errorf("Expected missing to be nil, got %v", res[0]["missing"])
	}
}

func TestYAMLResolver_InvalidYAML(t *testing.T) {
	resolver := &YAMLResolver{}
	yamlBytes := []byte(`[invalid: yaml:`)

	task := config.TaskConfig{
		Fields: []config.FieldConfig{{Name: "test", Selector: "test"}},
	}
	_, err := resolver.Resolve(yamlBytes, task)
	if err == nil {
		t.Fatal("Expected error for invalid YAML, got nil")
	}
}
