package xml

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/antchfx/xmlquery"
	"github.com/j75689/goscraper/internal/config"
)

// XMLResolver uses xmlquery to extract data using XPath.
type XMLResolver struct{}

// NewXMLResolver creates a new XMLResolver.
func NewXMLResolver() *XMLResolver {
	return &XMLResolver{}
}

// Resolve parses XML bytes and extracts fields based on XPath selectors.
func (r *XMLResolver) Resolve(data []byte, task config.TaskConfig) ([]map[string]interface{}, error) {
	doc, err := xmlquery.Parse(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("failed to parse XML: %w", err)
	}

	var results []map[string]interface{}

	if task.ListSelector != "" {
		nodes, err := xmlquery.QueryAll(doc, task.ListSelector)
		if err != nil {
			return nil, fmt.Errorf("list_selector %q is invalid: %w", task.ListSelector, err)
		}

		for _, node := range nodes {
			item := make(map[string]interface{})
			for _, field := range task.Fields {
				child, err := xmlquery.Query(node, field.Selector)
				if err != nil || child == nil {
					item[field.Name] = nil
					continue
				}
				var val string
				if field.Attr != "" {
					val = child.SelectAttr(field.Attr)
				} else {
					val = child.InnerText()
				}
				item[field.Name] = strings.TrimSpace(val)
			}
			results = append(results, item)
		}
	} else {
		// Single item mode
		result := make(map[string]interface{})
		for _, field := range task.Fields {
			node, err := xmlquery.Query(doc, field.Selector)
			if err != nil || node == nil {
				result[field.Name] = nil
				continue
			}
			var val string
			if field.Attr != "" {
				val = node.SelectAttr(field.Attr)
			} else {
				val = node.InnerText()
			}
			result[field.Name] = strings.TrimSpace(val)
		}
		results = append(results, result)
	}

	return results, nil
}
