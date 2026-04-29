package pkg

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Config struct {
	AppKey string
}

func configDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".qxti")
}

func configPath() string {
	return filepath.Join(configDir(), "config.toml")
}

func LoadConfig() (*Config, error) {
	data, err := os.ReadFile(configPath())
	if err != nil {
		return nil, err
	}

	cfg := &Config{}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "appkey") {
			parts := strings.SplitN(line, "=", 2)
			if len(parts) == 2 {
				val := strings.TrimSpace(parts[1])
				val = strings.Trim(val, `"`)
				cfg.AppKey = val
			}
		}
	}
	return cfg, nil
}

func SaveConfig(appkey string) error {
	dir := configDir()
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("create config dir: %w", err)
	}

	content := fmt.Sprintf("appkey = \"%s\"\n", appkey)
	if err := os.WriteFile(configPath(), []byte(content), 0600); err != nil {
		return fmt.Errorf("write config: %w", err)
	}
	return nil
}

// ResolveAppkey resolves the appkey with priority: explicit flag > env var > config file.
func ResolveAppkey(explicit string) (string, error) {
	if explicit != "" {
		return explicit, nil
	}
	if env := os.Getenv("TIX_APPKEY"); env != "" {
		return env, nil
	}
	cfg, err := LoadConfig()
	if err == nil && cfg.AppKey != "" {
		return cfg.AppKey, nil
	}
	return "", fmt.Errorf("appkey not found: set TIX_APPKEY env var, use --appkey flag, or run 'qxti config init'")
}
