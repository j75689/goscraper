package pipeline

import (
	"testing"

	"github.com/j75689/goscraper/pkg/config"
)

func TestTransformer_Process(t *testing.T) {
	transformer := NewTransformer()

	data := map[string]interface{}{
		"normal_text":   "   hello world   ",
		"html_text":     "<script>alert('xss')</script><b>bold text</b>",
		"entity_text":   "text&nbsp;with&amp;entities",
		"nil_val":       nil,
		"int_val":       123,
		"relative_link": "/path/to/page",
		"absolute_link": "https://example.com/path",
		"date_format":   "2026 年 05 月 15 日 09:50",
		"date_timestamp": "2026 年 05 月 15 日 09:50",
		"date_invalid":  "invalid date",
		"trim_text":     "###hello###",
		"remove_text":   "hello\n\tworld\n\t",
		"remove_before": "garbage___keep this",
		"remove_after":  "keep this___garbage",
	}

	fields := []config.FieldConfig{
		{Name: "normal_text"},
		{Name: "html_text", CleanHTML: true},
		{Name: "entity_text"},
		{Name: "nil_val"},
		{Name: "int_val"},
		{Name: "relative_link", BaseURL: "https://base.com"},
		{Name: "absolute_link", BaseURL: "https://base.com"},
		{Name: "date_format", ParseTime: "2006 年 01 月 02 日 15:04", FormatTime: "2006-01-02T15:04:05Z"},
		{Name: "date_timestamp", ParseTime: "2006 年 01 月 02 日 15:04", FormatTime: "timestamp"},
		{Name: "date_invalid", ParseTime: "2006 年 01 月 02 日 15:04", FormatTime: "2006-01-02T15:04:05Z"},
		{Name: "trim_text", Trim: "#"},
		{Name: "remove_text", Remove: []string{"\n", "\t"}},
		{Name: "remove_before", RemoveBefore: []string{"___"}},
		{Name: "remove_after", RemoveAfter: []string{"___"}},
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
	if result["relative_link"] != "https://base.com/path/to/page" {
		t.Errorf("Expected base url prepended, got '%v'", result["relative_link"])
	}
	if result["absolute_link"] != "https://example.com/path" {
		t.Errorf("Expected absolute url unchanged, got '%v'", result["absolute_link"])
	}
	if result["date_format"] != "2026-05-15T09:50:00Z" {
		t.Errorf("Expected date formatted to string, got '%v'", result["date_format"])
	}
	if result["date_timestamp"] != int64(1778838600) {
		t.Errorf("Expected date formatted to timestamp, got '%v'", result["date_timestamp"])
	}
	if result["date_invalid"] != "invalid date" {
		t.Errorf("Expected invalid date unchanged, got '%v'", result["date_invalid"])
	}
	if result["trim_text"] != "hello" {
		t.Errorf("Expected '#' trimmed, got '%v'", result["trim_text"])
	}
	if result["remove_text"] != "helloworld" {
		t.Errorf("Expected newlines and tabs removed, got '%v'", result["remove_text"])
	}
	if result["remove_before"] != "keep this" {
		t.Errorf("Expected prefix removed, got '%v'", result["remove_before"])
	}
	if result["remove_after"] != "keep this" {
		t.Errorf("Expected suffix removed, got '%v'", result["remove_after"])
	}
}
