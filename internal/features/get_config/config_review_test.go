package get_config_test

import (
	"testing"

	"github.com/MasayukiFukada/PjDoc/internal/features/get_config"
)

func TestConfigService_Review_RequiresNonEmptyHost(t *testing.T) {
	emptyHostURLs := []string{
		"http://",
		"https://",
		"https:///path",
	}
	for _, raw := range emptyHostURLs {
		t.Run(raw, func(t *testing.T) {
			cfg := get_config.NewConfigService(raw).GetConfig()
			if cfg.PlantUMLServer != "https://kroki.io" {
				t.Errorf("NewConfigService(%q) = %q, want default %q", raw, cfg.PlantUMLServer, "https://kroki.io")
			}
		})
	}
}
