package config

type Criteria struct {
	ForbiddenWords    []string `json:"forbidden_words"`
	ProfessionalCheck bool     `json:"professional_check"`
	Tone              string   `json:"tone"`
	ExcludePolitics   bool     `json:"exclude_politics"`
}

type Config struct {
	GeminiAPIKey string   `json:"gemini_api_key"`
	Criteria     Criteria `json:"criteria"`
}

func LoadConfig(path string) (*Config, error) {
	// Read JSON file
	// Unmarshal into Config struct
	// Validate (API key exists, etc.)
}
