package config

import "fmt"

// CredentialsConfig holds authentication credentials for HTTP requests.
// Used for MCP tools, API tools, webhook endpoints, and external service integrations.
//
// Supported types:
//   - "bearer"  — static Bearer token in Authorization header
//   - "api_key" — static key sent in a configurable header (default: X-API-Key)
//   - "basic"   — HTTP Basic auth (username + password)
//   - "oauth2"  — OAuth 2.0 Client Credentials grant; token is fetched and cached automatically
type CredentialsConfig struct {
	// Type of credential: "bearer", "api_key", "basic", or "oauth2"
	Type string `yaml:"type,omitempty" json:"type,omitempty"`

	// Token for bearer authentication
	Token string `yaml:"token,omitempty" json:"token,omitempty"`

	// APIKey for API key authentication
	APIKey string `yaml:"api_key,omitempty" json:"api_key,omitempty"`

	// APIKeyHeader is the header name for API key (default: X-API-Key)
	APIKeyHeader string `yaml:"api_key_header,omitempty" json:"api_key_header,omitempty"`

	// Username for basic authentication
	Username string `yaml:"username,omitempty" json:"username,omitempty"`

	// Password for basic authentication
	Password string `yaml:"password,omitempty" json:"password,omitempty"`

	// OAuth2 Client Credentials fields (type: oauth2)

	// TokenURL is the OAuth2 token endpoint.
	TokenURL string `yaml:"token_url,omitempty" json:"token_url,omitempty"`

	// ClientID is the OAuth2 client identifier.
	ClientID string `yaml:"client_id,omitempty" json:"client_id,omitempty"`

	// ClientSecret is the OAuth2 client secret.
	ClientSecret string `yaml:"client_secret,omitempty" json:"client_secret,omitempty"`

	// Scopes is the list of OAuth2 scopes to request.
	Scopes []string `yaml:"scopes,omitempty" json:"scopes,omitempty"`
}

// SetDefaults applies default values.
func (c *CredentialsConfig) SetDefaults() {
	if c.Type == "" {
		c.Type = "bearer"
	}
	if c.APIKeyHeader == "" {
		c.APIKeyHeader = "X-API-Key"
	}
}

// Validate checks the credentials configuration.
func (c *CredentialsConfig) Validate() error {
	switch c.Type {
	case "bearer":
		if c.Token == "" {
			return fmt.Errorf("credentials type %q requires token", c.Type)
		}
	case "api_key":
		if c.APIKey == "" {
			return fmt.Errorf("credentials type %q requires api_key", c.Type)
		}
	case "basic":
		if c.Username == "" || c.Password == "" {
			return fmt.Errorf("credentials type %q requires username and password", c.Type)
		}
	case "oauth2":
		if c.TokenURL == "" {
			return fmt.Errorf("credentials type %q requires token_url", c.Type)
		}
		if c.ClientID == "" {
			return fmt.Errorf("credentials type %q requires client_id", c.Type)
		}
		if c.ClientSecret == "" {
			return fmt.Errorf("credentials type %q requires client_secret", c.Type)
		}
	default:
		return fmt.Errorf("unknown credentials type %q (valid: bearer, api_key, basic, oauth2)", c.Type)
	}
	return nil
}
