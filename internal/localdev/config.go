// Package localdev provides the optional local development HTTPS boundary.
package localdev

import (
	"fmt"
	"strconv"
)

type Config struct {
	Port            int
	UpstreamPort    int
	CertificateFile string
	KeyFile         string
	Binary          string
}

func Load(lookup func(string) (string, bool)) (Config, error) {
	cfg := Config{Port: 8444, UpstreamPort: 8080}
	for _, field := range []struct {
		key   string
		value *int
	}{
		{"LOCAL_HTTPS_PROXY_PORT", &cfg.Port},
		{"APP_PORT", &cfg.UpstreamPort},
	} {
		if value, exists := lookup(field.key); exists {
			port, err := strconv.Atoi(value)
			if err != nil {
				return Config{}, fmt.Errorf("%s must be an integer port", field.key)
			}
			*field.value = port
		}
	}
	cfg.CertificateFile, _ = lookup("LOCAL_HTTPS_PROXY_CERT_FILE")
	cfg.KeyFile, _ = lookup("LOCAL_HTTPS_PROXY_KEY_FILE")
	return cfg, nil
}

func (cfg Config) Validate() error {
	if cfg.Port < 1 || cfg.Port > 65535 || cfg.UpstreamPort < 1 || cfg.UpstreamPort > 65535 || cfg.Port == cfg.UpstreamPort {
		return fmt.Errorf("HTTPS and APP_PORT must be distinct ports between 1 and 65535")
	}
	if cfg.CertificateFile == "" || cfg.KeyFile == "" {
		return fmt.Errorf("LOCAL_HTTPS_PROXY_CERT_FILE and LOCAL_HTTPS_PROXY_KEY_FILE are required")
	}
	return nil
}
