package aiconfig

type TAiModelConfig struct {
	Name    string
	Token   string
	BaseUrl string
}

func GetOllamaConfig() TAiModelConfig {
	return TAiModelConfig{
		Name:    "qwen2.5",
		Token:   "no-local-ollama-token",
		BaseUrl: "http://localhost:11434/v1",
	}
}
