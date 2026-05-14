package json

import (
	"testing"

	"github.com/j75689/goscraper/internal/config"
)

func TestJSONResolver_Resolve(t *testing.T) {
	resolver := &JSONResolver{}

	jsonBytes := []byte(`{
		"user": {
			"id": 101,
			"name": "Gopher"
		},
		"tags": ["go", "scraping"]
	}`)

	fields := []config.FieldConfig{
		{Name: "user_name", Selector: "user.name"},
		{Name: "user_id", Selector: "user.id"},
		{Name: "first_tag", Selector: "tags.0"},
		{Name: "missing", Selector: "address"},
	}

	res, err := resolver.Resolve(jsonBytes, fields)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if res["user_name"] != "Gopher" {
		t.Errorf("Expected 'Gopher', got %v", res["user_name"])
	}
	if res["user_id"] != float64(101) { // gjson parses numbers as float64
		t.Errorf("Expected 101, got %v", res["user_id"])
	}
	if res["first_tag"] != "go" {
		t.Errorf("Expected 'go', got %v", res["first_tag"])
	}
	if res["missing"] != nil {
		t.Errorf("Expected missing to be nil, got %v", res["missing"])
	}
}
