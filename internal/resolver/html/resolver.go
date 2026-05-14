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
func (r *HTMLResolver) Resolve(data []byte, task config.TaskConfig) ([]map[string]interface{}, error) {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("failed to parse HTML: %w", err)
	}

	var results []map[string]interface{}

	if task.ListSelector != "" {
		doc.Find(task.ListSelector).Each(func(i int, s *goquery.Selection) {
			item := make(map[string]interface{})
			for _, field := range task.Fields {
				var selection *goquery.Selection
				if field.Selector == "self" || field.Selector == "." {
					selection = s
				} else {
					selection = s.Find(field.Selector)
				}

				if selection.Length() == 0 {
					item[field.Name] = nil
					continue
				}
				item[field.Name] = r.extractValue(selection, field)
			}
			results = append(results, item)
		})
	} else {
		// Single item mode
		item := make(map[string]interface{})
		for _, field := range task.Fields {
			selection := doc.Find(field.Selector)
			if selection.Length() == 0 {
				item[field.Name] = nil
				continue
			}
			item[field.Name] = r.extractValue(selection, field)
		}
		results = append(results, item)
	}

	return results, nil
}

func (r *HTMLResolver) extractValue(selection *goquery.Selection, field config.FieldConfig) string {
	var val string
	if field.Attr != "" {
		val, _ = selection.First().Attr(field.Attr)
	} else {
		if field.CleanHTML {
			val = selection.First().Text()
		} else {
			val, _ = selection.First().Html()
		}
	}
	return strings.TrimSpace(val)
}
