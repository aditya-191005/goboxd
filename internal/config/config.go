package config

type Config struct {
	Languages []Language `yaml:"languages"`
}

type Language struct {
	ID               string     `yaml:"id"`
	Name             string     `yaml:"name"`
	SourceFilename   string     `yaml:"source_filename"`
	Run              RunConfig  `yaml:"run"`
}

type RunConfig struct {
	Cmd    string   `yaml:"cmd"`
	Args   []string `yaml:"args"`
	Limits Limits   `yaml:"limits"`
}

type Limits struct {
	WallTimeS   int `yaml:"wall_time_s"`
	MemoryKB    int `yaml:"memory_kb"`
	MaxProcesses int `yaml:"max_processes"`
}
type LanguageRegistry map[string]Language