package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Load parses a YAML file into a Config struct
func Load(filepath string) (*Config, error) {
	data, err := os.ReadFile(filepath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal yaml: %w", err)
	}

	if err := validate(&cfg); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	return &cfg, nil
}

func validate(cfg *Config) error {
	if len(cfg.Tasks) == 0 {
		return fmt.Errorf("at least one task must be defined")
	}

	for i, task := range cfg.Tasks {
		if task.TaskID == "" {
			return fmt.Errorf("task at index %d is missing task_id", i)
		}
		if task.URL == "" {
			return fmt.Errorf("task %q is missing url", task.TaskID)
		}
		if len(task.Fields) == 0 {
			return fmt.Errorf("task %q must have at least one field defined", task.TaskID)
		}
		for j, field := range task.Fields {
			if field.Name == "" {
				return fmt.Errorf("task %q field at index %d is missing name", task.TaskID, j)
			}
			if field.Selector == "" {
				return fmt.Errorf("task %q field %q is missing selector", task.TaskID, field.Name)
			}
		}
	}
	return nil
}
