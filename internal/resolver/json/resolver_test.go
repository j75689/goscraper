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

	task := config.TaskConfig{Fields: fields}

	res, err := resolver.Resolve(jsonBytes, task)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if len(res) == 0 {
		t.Fatalf("Expected results, got 0")
	}

	item := res[0]

	if item["user_name"] != "Gopher" {
		t.Errorf("Expected 'Gopher', got %v", item["user_name"])
	}
	if item["user_id"] != float64(101) { // gjson parses numbers as float64
		t.Errorf("Expected 101, got %v", item["user_id"])
	}
	if item["first_tag"] != "go" {
		t.Errorf("Expected 'go', got %v", item["first_tag"])
	}
	if item["missing"] != nil {
		t.Errorf("Expected missing to be nil, got %v", item["missing"])
	}
}
