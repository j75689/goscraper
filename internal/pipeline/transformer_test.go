package pipeline

import (
	"testing"

	"github.com/j75689/goscraper/internal/config"
)

func TestTransformer_Process(t *testing.T) {
	transformer := NewTransformer()

	data := map[string]interface{}{
		"normal_text": "   hello world   ",
		"html_text":   "<script>alert('xss')</script><b>bold text</b>",
		"entity_text": "text&nbsp;with&amp;entities",
		"nil_val":     nil,
		"int_val":     123,
	}

	fields := []config.FieldConfig{
		{Name: "normal_text"},
		{Name: "html_text", CleanHTML: true},
		{Name: "entity_text"},
		{Name: "nil_val"},
		{Name: "int_val"},
	}

	result := transformer.Process(data, fields)

	if result["normal_text"] != "hello world" {
		t.Errorf("Expected trimmed 'hello world', got '%v'", result["normal_text"])
	}
	if result["html_text"] != "bold text" { // Script removed, tags stripped
		t.Errorf("Expected 'bold text', got '%v'", result["html_text"])
	}
	if result["entity_text"] != "text\u00A0with&entities" {
		t.Errorf("Expected entity decoded text, got '%v'", result["entity_text"])
	}
	if result["nil_val"] != nil {
		t.Errorf("Expected nil to be preserved, got '%v'", result["nil_val"])
	}
	if result["int_val"] != 123 {
		t.Errorf("Expected int to be preserved, got '%v'", result["int_val"])
	}
}
