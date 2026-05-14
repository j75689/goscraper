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

func TestJSONResolver_ResolveList(t *testing.T) {
	resolver := &JSONResolver{}

	jsonBytes := []byte(`{
		"items": [
			{"id": 1, "name": "Apple"},
			{"id": 2, "name": "Banana"},
			{"id": 3, "name": "Cherry"}
		]
	}`)

	task := config.TaskConfig{
		ListSelector: "items",
		Fields: []config.FieldConfig{
			{Name: "id", Selector: "id"},
			{Name: "name", Selector: "name"},
			{Name: "missing", Selector: "qty"},
		},
	}

	res, err := resolver.Resolve(jsonBytes, task)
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
