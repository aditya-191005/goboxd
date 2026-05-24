package config

func BuildRegistry(cfg *Config) LanguageRegistry {

	registry := make(LanguageRegistry)

	for _, lang := range cfg.Languages {
		registry[lang.ID] = lang
	}

	return registry
}