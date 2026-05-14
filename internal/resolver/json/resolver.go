package json

import (
	"github.com/j75689/goscraper/internal/config"
	"github.com/tidwall/gjson"
)

// JSONResolver uses gjson to extract data using path queries.
type JSONResolver struct{}

// NewJSONResolver creates a new JSONResolver.
func NewJSONResolver() *JSONResolver {
	return &JSONResolver{}
}

// Resolve parses JSON bytes and extracts fields based on gjson paths.
func (r *JSONResolver) Resolve(data []byte, task config.TaskConfig) ([]map[string]interface{}, error) {
	result := make(map[string]interface{})

	for _, field := range task.Fields {
		val := gjson.GetBytes(data, field.Selector)

		if !val.Exists() {
			result[field.Name] = nil
			continue
		}

		result[field.Name] = val.Value()
	}

	return []map[string]interface{}{result}, nil
}
