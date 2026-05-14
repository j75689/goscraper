package exporter

import (
	"encoding/json"
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Export writes the results to the specified destination in the requested format.
func Export(results []map[string]interface{}, format string, dest string) error {
	var outputBytes []byte
	var err error

	switch format {
	case "json":
		outputBytes, err = json.MarshalIndent(results, "", "  ")
		if err != nil {
			return fmt.Errorf("failed to marshal to JSON: %w", err)
		}
	case "yaml", "yml":
		outputBytes, err = yaml.Marshal(results)
		if err != nil {
			return fmt.Errorf("failed to marshal to YAML: %w", err)
		}
	default:
		return fmt.Errorf("unsupported output format: %q", format)
	}

	if dest == "" {
		// Output to stdout
		fmt.Println(string(outputBytes))
		return nil
	}

	// Output to file
	err = os.WriteFile(dest, outputBytes, 0644)
	if err != nil {
		return fmt.Errorf("failed to write output to file %q: %w", dest, err)
	}

	return nil
}
