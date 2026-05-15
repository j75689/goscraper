package config

// Config represents the root configuration structure
type Config struct {
	Global GlobalConfig `yaml:"global"`
	Tasks  []TaskConfig `yaml:"tasks"`
}

// GlobalConfig holds global settings applied to all tasks
type GlobalConfig struct {
	MaxConcurrency int               `yaml:"max_concurrency"`
	Headers        map[string]string `yaml:"headers"`
}

// TaskConfig represents a single scraping task
type TaskConfig struct {
	TaskID       string            `yaml:"task_id"`
	URL          string            `yaml:"url"`
	ListSelector string            `yaml:"list_selector,omitempty"` // Selector for the container of each item in a list
	ParserType   string            `yaml:"parser_type"`
	Concurrency  int               `yaml:"concurrency"`
	Delay        int               `yaml:"delay,omitempty"` // Delay in milliseconds before executing the task
	Headers      map[string]string `yaml:"headers"`
	Fields       []FieldConfig     `yaml:"fields"`
	Model        string            `yaml:"model,omitempty"`  // Used for parser_type: "llm"
	Prompt       string            `yaml:"prompt,omitempty"` // Used for parser_type: "llm"
}

// FieldConfig defines how a specific field should be extracted
type FieldConfig struct {
	Name      string `yaml:"name"`
	Selector  string `yaml:"selector"`
	Attr       string `yaml:"attr,omitempty"`        // HTML attribute to extract (e.g., "src", "href")
	CleanHTML  bool   `yaml:"clean_html,omitempty"`  // Whether to strip HTML tags from the result
	BaseURL    string `yaml:"base_url,omitempty"`    // Base URL to prepend to the result
	ParseTime  string   `yaml:"parse_time,omitempty"`  // Go time layout to parse the extracted string (e.g., "2006-01-02")
	FormatTime string   `yaml:"format_time,omitempty"` // Go time layout to format the parsed time (e.g., "2006-01-02T15:04:05Z07:00", "timestamp")
	Trim         string   `yaml:"trim,omitempty"`          // Characters to trim from both ends (e.g., "\n\t")
	Remove       []string `yaml:"remove,omitempty"`        // Substrings to remove completely from the result (e.g., ["\n", "\t"])
	RemoveBefore []string `yaml:"remove_before,omitempty"` // Removes everything before these substrings (including the substring itself)
	RemoveAfter  []string `yaml:"remove_after,omitempty"`  // Removes everything after these substrings (including the substring itself)
}
