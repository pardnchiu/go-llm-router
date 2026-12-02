package llmrouter

const (
	// NOTE: binary
	PROVIDER_CLAUDE_CODE = "claude-code"
	PROVIDER_AGY         = "agy"

	// NOTE: oauth
	PROVIDER_CODEX   = "codex"
	PROVIDER_GROK    = "grok"
	PROVIDER_COPILOT = "copilot"

	// NOTE: api key
	PROVIDER_CLAUDE       = "claude"
	PROVIDER_OPENAI       = "openai"
	PROVIDER_GEMINI       = "gemini"
	PROVIDER_XAI          = "xai"
	PROVIDER_OPENROUTER   = "openrouter"
	PROVIDER_DEEPSEEK     = "deepseek"
	PROVIDER_MISTRAL      = "mistral"
	PROVIDER_NVIDIA       = "nvidia"
	PROVIDER_OLLAMA_CLOUD = "ollama-cloud"
	PROVIDER_CLOUDFLARE   = "cloudflare"
	PROVIDER_COMPAT       = "compat"

	// NOTE: api key decision model
	PROVIDER_TYPESAFE = "typesafe"
)

func Providers() []string {
	return []string{
		PROVIDER_CLAUDE_CODE,
		PROVIDER_AGY,

		PROVIDER_CODEX,
		PROVIDER_GROK,
		PROVIDER_COPILOT,

		PROVIDER_CLAUDE,
		PROVIDER_OPENAI,
		PROVIDER_GEMINI,
		PROVIDER_XAI,
		PROVIDER_OPENROUTER,
		PROVIDER_DEEPSEEK,
		PROVIDER_MISTRAL,
		PROVIDER_NVIDIA,
		PROVIDER_OLLAMA_CLOUD,
		PROVIDER_CLOUDFLARE,
	}
}
