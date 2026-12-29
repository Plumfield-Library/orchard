package constants

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"time"
)

var (
	current *Config
	once    sync.Once
)

var SessionCookieName = "plumfield-session"
var MagicLinkCookieName = "plumfield-magic-link"
var SessionCookieDomain = "localhost"
var configFile = "config.json"

//go:generate go run github.com/Plumfield-Library/orchard/cmd/gen
type Config struct {
	Schema string `json:"$schema,omitempty"`
	// The name to give to the session cookie
	SessionCookieName string `json:"session_cookie_name" jsonschema:"default=orchard-session"`
	// The website domain to set the Domain field of the session cookie to
	SessionCookieDomain string `json:"session_cookie_domain"`
	// The name of the session token for Magic Link login
	MagicLinkTokenName string `json:"magic_link_cookie_name" jsonschema:"default=orchard-magic-link"`
	// The name of the library.
	LibraryName string `json:"library_name"`
	// The library's email
	LibraryEmail string `json:"library_email"`
	// The duration of a hold
	HoldDuration time.Duration `json:"hold_duration"`
	// Magic Link expiration time (minutes)
	MagicLinkExpTime time.Duration `json:"magic_link_exp_time"`
	// Login session expiration time (days)
	SessionExpTime time.Duration `json:"session_exp_time"`
	// Token issuer
	Issuer string `json:"token_issuer" jsonschema:"default=orchard-library-catalog-server"`
	// Session audience
	SessionAudience string `json:"session_audience" jsonschema:"default=orchard-library-catalog"`
	// Magic link audience
	MagicLinkAudience string `json:"magic_link_audience" jsonschema:"default=orchard-magic-link"`
	// Flag to point turso at a local dev sqld server instead of Turso cloud
	Dev bool `json:"dev"`
}

func Load(path string) (*Config, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}
	cfg := Config{}

	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&cfg); err != nil {
		return nil, fmt.Errorf("parse config %s: %w", configFile, err)
	}
	return &cfg, nil
}
func Init(path string) error {
	var err error
	once.Do(func() {
		current, err = Load(path)
	})
	return err
}
func Get() *Config {
	if current == nil {
		panic("config.Get called before config.Init")
	}
	return current
}
