package test_scenarios

import (
	"testing"

	"github.com/siti-nabila/rest-orc/internal/localdev"
	"github.com/siti-nabila/rest-orc/test/shared/testutils"
)

func All() []testutils.Scenario {
	return []testutils.Scenario{
		{Name: "local settings require distinct ports and certificate paths", Run: configuration},
		{Name: "proxy preserves cookies body query and context without trusting IP claims", Run: forwarding},
		{Name: "proxy rejects invalid targets chunking and oversized bodies", Run: boundaries},
		{Name: "proxy hides upstream errors and preserves HEAD representation length", Run: responses},
		{Name: "verified TLS and cancellation stop the proxy and owned REST child", Run: cancellation},
		{Name: "REST startup and exit failures close the HTTPS listener", Run: failures},
	}
}

func configuration(t *testing.T) {
	for _, tc := range []struct {
		name string
		env  map[string]string
		bad  bool
	}{
		{"defaults", map[string]string{}, false},
		{"overrides", map[string]string{"APP_PORT": "8081", "LOCAL_HTTPS_PROXY_PORT": "8445"}, false},
		{"noninteger", map[string]string{"APP_PORT": "no"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg, err := localdev.Load(func(key string) (string, bool) { v, ok := tc.env[key]; return v, ok })
			if (err != nil) != tc.bad {
				t.Fatalf("Load error: %v", err)
			}
			if !tc.bad {
				cfg.CertificateFile, cfg.KeyFile = "certificate", "key"
				if err := cfg.Validate(); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
	for _, cfg := range []localdev.Config{
		{Port: 8080, UpstreamPort: 8080, CertificateFile: "c", KeyFile: "k"},
		{Port: 0, UpstreamPort: 8080, CertificateFile: "c", KeyFile: "k"},
		{Port: 8444, UpstreamPort: 65536, CertificateFile: "c", KeyFile: "k"},
		{Port: 8444, UpstreamPort: 8080},
	} {
		if cfg.Validate() == nil {
			t.Fatal("invalid settings accepted")
		}
	}
}
