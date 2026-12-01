package config

import (
	"fmt"
	"os"
)

// LLMProvider identifies the LLM provider type.
type LLMProvider string

const (
	LLMProviderAnthropic LLMProvider = "anthropic"
	LLMProviderOpenAI    LLMProvider = "openai"
	LLMProviderGemini    LLMProvider = "gemini"
	LLMProviderOllama    LLMProvider = "ollama"
	LLMProviderDeepSeek  LLMProvider = "deepseek"
	LLMProviderGroq      LLMProvider = "groq"
	LLMProviderMistral   LLMProvider = "mistral"
	LLMProviderCohere    LLMProvider = "cohere"
)

// LLMConfig configures an LLM provider.
type LLMConfig struct {
	// Provider type (anthropic, openai, gemini, ollama).
	Provider LLMProvider `yaml:"provider,omitempty" json:"provider,omitempty" jsonschema:"title=Provider,description=LLM provider,enum=anthropic,enum=openai,enum=gemini,enum=ollama,default=anthropic"`

	// Model name (e.g., "claude-sonnet-5-5", "gpt-6.2-sol").
	Model string `yaml:"model,omitempty" json:"model,omitempty" jsonschema:"title=Model,description=Model identifier"`

	// APIKey for authentication. Supports ${VAR} expansion.
	APIKey string `yaml:"api_key,omitempty" json:"api_key,omitempty" jsonschema:"title=API Key,description=API key for authentication (use ${ENV_VAR})"`

	// BaseURL overrides the default API endpoint.
	BaseURL string `yaml:"base_url,omitempty" json:"base_url,omitempty" jsonschema:"title=Base URL,description=Custom base URL for API endpoint"`

	// Temperature for generation (0.0 - 2.0).
	// Omitted unless TemperatureEnabled is true, or this value is set while the switch is unset.
	Temperature *float64 `yaml:"temperature,omitempty" json:"temperature,omitempty" jsonschema:"title=Temperature,description=Sampling temperature sent when the switch is on or when a value is set and the switch is omitted,minimum=0,maximum=2"`

	// TemperatureEnabled controls whether temperature is included in provider requests.
	// False omits the parameter even when Temperature is set. True sends Temperature,
	// or 0.7 when Temperature is unset. Nil sends Temperature only when it is set.
	TemperatureEnabled *bool `yaml:"temperature_enabled,omitempty" json:"temperature_enabled,omitempty" jsonschema:"title=Temperature Enabled,description=Send the temperature parameter. Turn off for models that reject it."`

	// MaxTokens limits response length.
	MaxTokens int `yaml:"max_tokens,omitempty" json:"max_tokens,omitempty" jsonschema:"title=Max Tokens,description=Maximum tokens to generate,minimum=1,default=4096"`

	// MaxToolOutputLength limits the length of tool outputs to prevent context overflow.
	// 0 means unlimited.
	MaxToolOutputLength int `yaml:"max_tool_output_length,omitempty" json:"max_tool_output_length,omitempty" jsonschema:"title=Max Tool Output Length,description=Maximum output length for tools tokens to avoid context length error,minimum=0,default=0"`

	// Thinking enables extended thinking (Claude).
	Thinking *ThinkingConfig `yaml:"thinking,omitempty" json:"thinking,omitempty" jsonschema:"title=Thinking Configuration,description=Extended thinking configuration (Claude)"`

	// UseChatCompletions forces the OpenAI provider to use /chat/completions
	// instead of /responses. Required for Azure OpenAI and other compatible gateways.
	UseChatCompletions bool `yaml:"use_chat_completions,omitempty" json:"use_chat_completions,omitempty" jsonschema:"title=Use Chat Completions,description=Use /chat/completions API instead of /responses (for Azure OpenAI and compatible gateways)"`

	// Headers are extra HTTP headers sent with every LLM request.
	Headers map[string]string `yaml:"headers,omitempty" json:"headers,omitempty" jsonschema:"title=Headers,description=Extra HTTP headers sent with every LLM request"`
}

// ThinkingConfig configures extended thinking (Claude).
type ThinkingConfig struct {
	// Enabled turns on extended thinking.
	Enabled *bool `yaml:"enabled,omitempty" json:"enabled,omitempty" jsonschema:"title=Enabled,description=Enable extended thinking,default=true"`

	// BudgetTokens is the token budget for thinking.
	BudgetTokens int `yaml:"budget_tokens,omitempty" json:"budget_tokens,omitempty" jsonschema:"title=Budget Tokens,description=Token budget for thinking,minimum=1,default=1024"`
}

// SetDefaults applies default values.
func (c *LLMConfig) SetDefaults() {
	// Auto-detect provider from environment if not set
	if c.Provider == "" {
		c.Provider = detectProviderFromEnv()
	}

	// Set default model per provider
	if c.Model == "" {
		switch c.Provider {
		case LLMProviderAnthropic:
			c.Model = "claude-haiku-5-5"
		case LLMProviderOpenAI:
			c.Model = "gpt-6.2-sol"
		case LLMProviderGemini:
			c.Model = "gemini-4-hydrogen"
		case LLMProviderOllama:
			c.Model = "qwen3.8"
		}
	}

	// Get API key from environment if not set
	if c.APIKey == "" {
		c.APIKey = getAPIKeyFromEnv(c.Provider)
	}

	// Temperature is not defaulted. Leaving it unset omits the parameter,
	// which models such as current OpenAI reasoning models require.
	// Set temperature_enabled: true to send 0.7 when no value is configured.

	// Default max tokens
	// NOTE: We do NOT set a default here anymore.
	// 0 means "use provider default" (which is often "infinity" for OpenAI).
	// Providers that require a max token limit (like Anthropic) handles 0 in their own New() method.

	// Default thinking config
	if c.Thinking != nil {
		if c.Thinking.Enabled == nil {
			c.Thinking.Enabled = BoolPtr(true)
		}
		if c.Thinking.BudgetTokens == 0 {
			c.Thinking.BudgetTokens = 1024
		}
	}
}

// Validate checks the LLM configuration.
func (c *LLMConfig) Validate() error {
	validProviders := map[LLMProvider]bool{
		LLMProviderAnthropic: true,
		LLMProviderOpenAI:    true,
		LLMProviderGemini:    true,
		LLMProviderOllama:    true,
		LLMProviderDeepSeek:  true,
		LLMProviderGroq:      true,
		LLMProviderMistral:   true,
		LLMProviderCohere:    true,
	}

	if c.Provider != "" && !validProviders[c.Provider] {
		return fmt.Errorf("invalid provider %q (valid: anthropic, openai, gemini, ollama, deepseek, groq, mistral, cohere)", c.Provider)
	}

	// Ollama doesn't require API key
	if c.Provider != LLMProviderOllama && c.APIKey == "" {
		envVar := getAPIKeyEnvVarName(c.Provider)
		return fmt.Errorf("api_key is required for provider %q (set %s environment variable or provide api_key in config)", c.Provider, envVar)
	}

	if c.Temperature != nil && (*c.Temperature < 0 || *c.Temperature > 2) {
		return fmt.Errorf("temperature must be between 0 and 2")
	}

	return nil
}

// getAPIKeyEnvVarName returns the environment variable name for a provider's API key.
func getAPIKeyEnvVarName(provider LLMProvider) string {
	switch provider {
	case LLMProviderAnthropic:
		return "ANTHROPIC_API_KEY"
	case LLMProviderOpenAI:
		return "OPENAI_API_KEY"
	case LLMProviderGemini:
		return "GEMINI_API_KEY"
	case LLMProviderDeepSeek:
		return "DEEPSEEK_API_KEY"
	case LLMProviderGroq:
		return "GROQ_API_KEY"
	case LLMProviderMistral:
		return "MISTRAL_API_KEY"
	case LLMProviderCohere:
		return "COHERE_API_KEY"
	default:
		return "<PROVIDER>_API_KEY"
	}
}

// detectProviderFromEnv detects provider based on available API keys.
func detectProviderFromEnv() LLMProvider {
	if os.Getenv("ANTHROPIC_API_KEY") != "" {
		return LLMProviderAnthropic
	}
	if os.Getenv("OPENAI_API_KEY") != "" {
		return LLMProviderOpenAI
	}
	if os.Getenv("GEMINI_API_KEY") != "" || os.Getenv("GOOGLE_API_KEY") != "" {
		return LLMProviderGemini
	}
	// Default to Ollama (no API key required)
	return LLMProviderOllama
}

// getAPIKeyFromEnv gets the API key for a provider from environment.
func getAPIKeyFromEnv(provider LLMProvider) string {
	switch provider {
	case LLMProviderAnthropic:
		return os.Getenv("ANTHROPIC_API_KEY")
	case LLMProviderOpenAI:
		return os.Getenv("OPENAI_API_KEY")
	case LLMProviderGemini:
		if key := os.Getenv("GEMINI_API_KEY"); key != "" {
			return key
		}
		return os.Getenv("GOOGLE_API_KEY")
	case LLMProviderDeepSeek:
		return os.Getenv("DEEPSEEK_API_KEY")
	case LLMProviderGroq:
		return os.Getenv("GROQ_API_KEY")
	case LLMProviderMistral:
		return os.Getenv("MISTRAL_API_KEY")
	case LLMProviderCohere:
		return os.Getenv("COHERE_API_KEY")
	case LLMProviderOllama:
		return "" // Ollama doesn't need API key
	default:
		return ""
	}
}
