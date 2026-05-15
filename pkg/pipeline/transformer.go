package pipeline

import (
	"html"
	"strings"
	"time"

	"github.com/j75689/goscraper/pkg/config"
	"github.com/microcosm-cc/bluemonday"
)

// Transformer handles data sanitization and normalization
type Transformer struct {
	policy *bluemonday.Policy
}

// NewTransformer creates a new Transformer instance
func NewTransformer() *Transformer {
	return &Transformer{
		policy: bluemonday.StrictPolicy(), // StrictPolicy removes all HTML elements
	}
}

// Process takes the raw extracted map and applies the field rules (sanitization/normalization)
func (t *Transformer) Process(data map[string]interface{}, fields []config.FieldConfig) map[string]interface{} {
	result := make(map[string]interface{})

	// Create a fast lookup for field configurations
	fieldMap := make(map[string]config.FieldConfig)
	for _, f := range fields {
		fieldMap[f.Name] = f
	}

	for key, val := range data {
		if val == nil {
			result[key] = nil
			continue
		}

		fieldConfig := fieldMap[key]

		// Only process strings; preserve other types (int, float64, bool, etc.) as-is
		strVal, ok := val.(string)
		if !ok {
			result[key] = val
			continue
		}

		cleaned := t.clean(strVal, fieldConfig.CleanHTML)

		// Apply RemoveBefore
		for _, rb := range fieldConfig.RemoveBefore {
			if rb != "" {
				idx := strings.Index(cleaned, rb)
				if idx != -1 {
					cleaned = cleaned[idx+len(rb):]
				}
			}
		}

		// Apply RemoveAfter
		for _, ra := range fieldConfig.RemoveAfter {
			if ra != "" {
				idx := strings.Index(cleaned, ra)
				if idx != -1 {
					cleaned = cleaned[:idx]
				}
			}
		}

		// Apply Remove completely
		for _, r := range fieldConfig.Remove {
			cleaned = strings.ReplaceAll(cleaned, r, "")
		}

		// Apply custom Trim if provided
		if fieldConfig.Trim != "" {
			cleaned = strings.Trim(cleaned, fieldConfig.Trim)
		}

		// Optional: final trim space after custom removals
		cleaned = strings.TrimSpace(cleaned)

		// Date/Time Parsing and Formatting
		if fieldConfig.ParseTime != "" && fieldConfig.FormatTime != "" && cleaned != "" {
			parsedTime, err := time.Parse(fieldConfig.ParseTime, cleaned)
			if err == nil {
				if fieldConfig.FormatTime == "unix" || fieldConfig.FormatTime == "timestamp" {
					result[key] = parsedTime.Unix()
					continue
				}
				cleaned = parsedTime.Format(fieldConfig.FormatTime)
			}
		}

		// Prepend BaseURL if defined
		if fieldConfig.BaseURL != "" && cleaned != "" {
			// Basic check to avoid double-prepending if it's already an absolute URL
			if !strings.HasPrefix(cleaned, "http://") && !strings.HasPrefix(cleaned, "https://") {
				cleaned = strings.TrimSuffix(fieldConfig.BaseURL, "/") + "/" + strings.TrimPrefix(cleaned, "/")
			}
		}
		result[key] = cleaned
	}

	return result
}

func (t *Transformer) clean(value string, cleanHTML bool) string {
	if cleanHTML {
		value = t.policy.Sanitize(value)
	}

	// Unescape HTML entities (e.g., &nbsp; -> space)
	value = html.UnescapeString(value)

	// Trim leading/trailing whitespace
	value = strings.TrimSpace(value)

	// Optional: We can add newline compression here if required,
	// but TrimSpace + bluemonday usually handles the worst of it.

	return value
}
