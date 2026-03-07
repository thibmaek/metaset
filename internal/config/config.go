package config

import "os"

type Config struct {
	OpenAIBaseURL string
	OpenAIAPIKey  string
	Model         string
	Genres        []string
}

func Load() Config {
	base := os.Getenv("METASET_OPENAI_BASE_URL")
	if base == "" {
		base = "http://localhost:4000"
	}

	model := os.Getenv("METASET_OPENAI_MODEL")
	if model == "" {
		model = "gpt-4o-mini"
	}

	return Config{
		OpenAIBaseURL: base,
		OpenAIAPIKey:  os.Getenv("METASET_OPENAI_API_KEY"),
		Model:         model,
		Genres: []string{
			"Acid",
			"Ambient",
			"Breakbeat",
			"Deep House",
			"Disco",
			"Drum & Bass",
			"Dubstep",
			"EBM",
			"Electro",
			"Experimental",
			"Hip Hop",
			"House",
			"Italo Disco",
			"Tech House",
			"Techno",
			"Trance",
			"UK Garage",
		},
	}
}
