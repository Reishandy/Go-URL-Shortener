package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// config holds runtime settings loaded from environment variables.
type config struct {
	addr             string
	env              string
	dbPath           string
	trustProxy       bool
	trustedOrigins   []string
	rateLimitRPS     float64
	rateLimitBurst   int
	rateLimitEnabled bool
	adminPassword    string
	tokenExpiryHours time.Duration
}

// loadConfig reads environment variables via getenv and validates required defaults.
func loadConfig(getenv func(string) string) (config, error) {
	cfg := config{
		addr:             envString(getenv, "API_ADDR", "127.0.0.1:4000"),
		env:              envString(getenv, "API_ENV", "development"),
		dbPath:           envString(getenv, "API_DB_PATH", "./links.db"),
		trustProxy:       false,
		rateLimitRPS:     10,
		rateLimitBurst:   20,
		rateLimitEnabled: true,
		adminPassword:    "",
		tokenExpiryHours: 24 * time.Hour,
	}

	switch cfg.env {
	case "development", "production":
	default:
		return config{}, fmt.Errorf("invalid API_ENV %q: must be development or production", cfg.env)
	}

	if raw := strings.TrimSpace(getenv("API_TRUST_PROXY")); raw != "" {
		v, err := strconv.ParseBool(raw)
		if err != nil {
			return config{}, fmt.Errorf("invalid API_TRUST_PROXY %q", raw)
		}

		cfg.trustProxy = v
	}

	if raw := strings.TrimSpace(getenv("API_TRUSTED_ORIGINS")); raw != "" {
		for origin := range strings.SplitSeq(raw, ",") {
			if trimmed := strings.TrimSpace(origin); trimmed != "" {
				cfg.trustedOrigins = append(cfg.trustedOrigins, trimmed)
			}
		}
	}

	if raw := strings.TrimSpace(getenv("API_RATE_LIMIT_RPS")); raw != "" {
		v, err := strconv.ParseFloat(raw, 64)
		if err != nil || v <= 0 {
			return config{}, fmt.Errorf("invalid API_RATE_LIMIT_RPS %q", raw)
		}

		cfg.rateLimitRPS = v
	}

	if raw := strings.TrimSpace(getenv("API_RATE_LIMIT_BURST")); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 1 {
			return config{}, fmt.Errorf("invalid API_RATE_LIMIT_BURST %q", raw)
		}

		cfg.rateLimitBurst = v
	}

	if raw := strings.TrimSpace(getenv("API_RATE_LIMIT_ENABLED")); raw != "" {
		v, err := strconv.ParseBool(raw)
		if err != nil {
			return config{}, fmt.Errorf("invalid API_RATE_LIMIT_ENABLED %q", raw)
		}

		cfg.rateLimitEnabled = v
	}

	adminPassword := strings.TrimSpace(getenv("API_ADMIN_PASSWORD"))

	if adminPassword == "" {
		return config{}, fmt.Errorf("API_ADMIN_PASSWORD must be provided")
	}
	cfg.adminPassword = adminPassword

	if raw := strings.TrimSpace(getenv("API_TOKEN_EXPIRY_HOURS")); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 1 {
			return config{}, fmt.Errorf("invalid API_TOKEN_EXPIRY_HOURS %q", raw)
		}

		cfg.tokenExpiryHours = time.Duration(v) * time.Hour
	}

	return cfg, nil
}

// envString returns a trimmed environment values or fallback when unset/blank.
func envString(getenv func(string) string, key, fallback string) string {
	if v := strings.TrimSpace(getenv(key)); v != "" {
		return v
	}

	return fallback
}
