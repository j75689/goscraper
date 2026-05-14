package json

import (
	"fmt"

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
	var results []map[string]interface{}

	if task.ListSelector != "" {
		list := gjson.GetBytes(data, task.ListSelector)
		if !list.IsArray() {
			return nil, fmt.Errorf("list_selector %q does not point to an array", task.ListSelector)
		}

		list.ForEach(func(key, value gjson.Result) bool {
			item := make(map[string]interface{})
			for _, field := range task.Fields {
				val := value.Get(field.Selector)
				if !val.Exists() {
					item[field.Name] = nil
					continue
				}
				item[field.Name] = val.Value()
			}
			results = append(results, item)
			return true // keep iterating
		})
	} else {
		// Single item mode
		result := make(map[string]interface{})
		for _, field := range task.Fields {
			val := gjson.GetBytes(data, field.Selector)
			if !val.Exists() {
				result[field.Name] = nil
				continue
			}
			result[field.Name] = val.Value()
		}
		results = append(results, result)
	}

	return results, nil
}

