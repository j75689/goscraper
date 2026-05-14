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

	return []map[string]interface{}{result}, nil
}
