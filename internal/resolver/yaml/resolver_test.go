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

	res, err := resolver.Resolve(yamlBytes, fields)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if res["port"] != float64(8080) { // YAML/JSON numbers become float64
		t.Errorf("Expected 8080, got %v", res["port"])
	}
	if res["host"] != "localhost" {
		t.Errorf("Expected 'localhost', got %v", res["host"])
	}
	if res["first_feature"] != "logging" {
		t.Errorf("Expected 'logging', got %v", res["first_feature"])
	}
	if res["missing"] != nil {
		t.Errorf("Expected missing to be nil, got %v", res["missing"])
	}
}

func TestYAMLResolver_InvalidYAML(t *testing.T) {
	resolver := &YAMLResolver{}
	yamlBytes := []byte(`[invalid: yaml:`)

	_, err := resolver.Resolve(yamlBytes, []config.FieldConfig{{Name: "test", Selector: "test"}})
	if err == nil {
		t.Fatal("Expected error for invalid YAML, got nil")
	}
}
