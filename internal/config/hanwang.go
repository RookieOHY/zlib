package config

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/heartleo/zlib/internal/zlib"
)

func HanwangConfigPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "zlib", "hanwang.json")
}

func LoadHanwangConfig() (zlib.HanwangConfig, error) {
	data, err := os.ReadFile(HanwangConfigPath())
	if err != nil {
		return zlib.HanwangConfig{}, err
	}
	var cfg zlib.HanwangConfig
	return cfg, json.Unmarshal(data, &cfg)
}

func SaveHanwangConfig(cfg zlib.HanwangConfig) error {
	path := HanwangConfigPath()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0600)
}
