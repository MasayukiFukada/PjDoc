package get_config

import (
	"net/url"
	"strings"
)

const defaultPlantUMLServer = "https://kroki.io"

// AppConfig はクライアント（フロントエンド）に提供するアプリケーション設定です。
type AppConfig struct {
	PlantUMLServer string `json:"plantumlServer"`
}

// ConfigService は設定保持と提供を行うサービスです。
type ConfigService struct {
	config AppConfig
}

// NewConfigService は新しい ConfigService を生成します。
// http/https スキーム以外または不正な URL が指定された場合はデフォルト値を使用します。
func NewConfigService(plantUMLServer string) *ConfigService {
	cleaned := strings.TrimSpace(plantUMLServer)
	if !isValidHTTPURL(cleaned) {
		cleaned = defaultPlantUMLServer
	}
	return &ConfigService{
		config: AppConfig{
			PlantUMLServer: cleaned,
		},
	}
}

func isValidHTTPURL(raw string) bool {
	if raw == "" {
		return false
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return false
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return false
	}
	return parsed.Host != ""
}

// GetConfig は現在の設定を返します。
func (s *ConfigService) GetConfig() AppConfig {
	return s.config
}
