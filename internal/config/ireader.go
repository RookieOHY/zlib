package config

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/heartleo/zlib/internal/zlib"
)

func IReaderConfigPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "zlib", "ireader.json")
}

func LoadIReaderConfig() (zlib.IReaderConfig, error) {
	data, err := os.ReadFile(IReaderConfigPath())
	if err != nil {
		return zlib.IReaderConfig{}, err
	}
	var cfg zlib.IReaderConfig
	return cfg, json.Unmarshal(data, &cfg)
}

func SaveIReaderConfig(cfg zlib.IReaderConfig) error {
	path := IReaderConfigPath()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0600)
}
