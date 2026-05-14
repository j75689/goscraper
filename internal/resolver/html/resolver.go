package html

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/j75689/goscraper/internal/config"
)

// HTMLResolver uses goquery to extract data using CSS selectors.
type HTMLResolver struct{}

// NewHTMLResolver creates a new HTMLResolver.
func NewHTMLResolver() *HTMLResolver {
	return &HTMLResolver{}
}

// Resolve parses HTML bytes and extracts fields based on CSS selectors.
func (r *HTMLResolver) Resolve(data []byte, fields []config.FieldConfig) (map[string]interface{}, error) {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("failed to parse HTML: %w", err)
	}

	result := make(map[string]interface{})

	for _, field := range fields {
		selection := doc.Find(field.Selector)
		
		// If nothing is found, return nil for this field to fulfill "Robustness: no panic"
		if selection.Length() == 0 {
			result[field.Name] = nil
			continue
		}

		var val string
		if field.Attr != "" {
			// Extract attribute
			val, _ = selection.First().Attr(field.Attr)
		} else {
			// Extract inner text
			if field.CleanHTML {
				val = selection.First().Text() // Text() strips tags inherently, but Transformer will do more later
			} else {
				// If clean_html is false, we might want outer/inner HTML, but usually Text() is safer.
				// We'll extract HTML if clean_html is explicitly false and they just want raw content.
				val, _ = selection.First().Html()
			}
		}

		result[field.Name] = strings.TrimSpace(val)
	}

	return result, nil
}
