package html

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/j75689/goscraper/pkg/config"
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

	// Global cleanup: remove tags that are almost never needed for data extraction
	doc.Find("script, style, iframe, noscript").Remove()

	var results []map[string]interface{}
// ... rest of Resolve ...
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
	if field.Attr != "" {
		val, _ := selection.First().Attr(field.Attr)
		return strings.TrimSpace(val)
	}

	var vals []string
	selection.Each(func(i int, s *goquery.Selection) {
		if field.CleanHTML {
			vals = append(vals, strings.TrimSpace(s.Text()))
		} else {
			h, _ := s.Html()
			vals = append(vals, strings.TrimSpace(h))
		}
	})

	separator := " "
	if field.CleanHTML && selection.Length() > 1 {
		separator = "\n\n"
	}

	return strings.TrimSpace(strings.Join(vals, separator))
}
