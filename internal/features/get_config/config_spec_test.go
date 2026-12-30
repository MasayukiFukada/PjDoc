package get_config_test

import (
	"testing"

	"github.com/MasayukiFukada/PjDoc/internal/features/get_config"
)

func TestConfigService_Spec_ValidatesScheme(t *testing.T) {
	invalidURLs := []string{
		"javascript:alert(1)",
		"data:text/html,hi",
		"file:///etc/passwd",
		"ftp://example.com",
		"not-a-url",
	}
	for _, raw := range invalidURLs {
		t.Run("invalid_"+raw, func(t *testing.T) {
			cfg := get_config.NewConfigService(raw).GetConfig()
			if cfg.PlantUMLServer != "https://kroki.io" {
				t.Errorf("NewConfigService(%q) = %q, want default %q", raw, cfg.PlantUMLServer, "https://kroki.io")
			}
		})
	}

	validURLs := []string{
		"http://localhost:8000",
		"https://kroki.example.com/prefix",
	}
	for _, raw := range validURLs {
		t.Run("valid_"+raw, func(t *testing.T) {
			cfg := get_config.NewConfigService(raw).GetConfig()
			if cfg.PlantUMLServer != raw {
				t.Errorf("NewConfigService(%q) = %q, want %q", raw, cfg.PlantUMLServer, raw)
			}
		})
	}
}
