package yaml

import (
	"encoding/json"
	"fmt"

	"github.com/j75689/goscraper/internal/config"
	"github.com/tidwall/gjson"
	"gopkg.in/yaml.v3"
)

// YAMLResolver parses YAML and then uses gjson path queries to extract data.
type YAMLResolver struct{}

// NewYAMLResolver creates a new YAMLResolver.
func NewYAMLResolver() *YAMLResolver {
	return &YAMLResolver{}
}

// Resolve parses YAML bytes, converts to JSON internally, and extracts fields using gjson.
func (r *YAMLResolver) Resolve(data []byte, task config.TaskConfig) ([]map[string]interface{}, error) {
	// Unmarshal YAML to a generic interface
	var yamlData interface{}
	if err := yaml.Unmarshal(data, &yamlData); err != nil {
		return nil, fmt.Errorf("failed to parse YAML: %w", err)
	}

	// Marshal to JSON to leverage gjson's fast path extraction
	jsonData, err := json.Marshal(yamlData)
	if err != nil {
		return nil, fmt.Errorf("failed to convert YAML to JSON for parsing: %w", err)
	}

	var results []map[string]interface{}

	if task.ListSelector != "" {
		list := gjson.GetBytes(jsonData, task.ListSelector)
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
			return true
		})
	} else {
		// Single item mode
		result := make(map[string]interface{})
		for _, field := range task.Fields {
			val := gjson.GetBytes(jsonData, field.Selector)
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
