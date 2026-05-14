package resolver

import (
	"fmt"

	"github.com/j75689/goscraper/internal/config"
	"github.com/j75689/goscraper/internal/resolver/html"
	"github.com/j75689/goscraper/internal/resolver/json"
	"github.com/j75689/goscraper/internal/resolver/xml"
	"github.com/j75689/goscraper/internal/resolver/yaml"
)

// Resolver is the unified interface for all parser engines.
type Resolver interface {
	Resolve(data []byte, fields []config.FieldConfig) (map[string]interface{}, error)
}

// GetResolver is a factory function that returns the appropriate Resolver based on parser_type.
func GetResolver(parserType string) (Resolver, error) {
	switch parserType {
	case "html":
		return html.NewHTMLResolver(), nil
	case "json":
		return json.NewJSONResolver(), nil
	case "xml", "xpath":
		return xml.NewXMLResolver(), nil
	case "yaml":
		return yaml.NewYAMLResolver(), nil
	case "llm":
		return nil, fmt.Errorf("llm resolver is planned for a future release (V1.1)")
	default:
		return nil, fmt.Errorf("unsupported parser_type: %q", parserType)
	}
}
