package utils

import (
	"DBAssistant/pkg/models"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

func LoadConfig(path string) (*models.Config, error) {
	env := os.Getenv("ENV")
	if env == "" {
		env = "dev"
	}

	envConfigPath := filepath.Join(filepath.Dir(path), fmt.Sprintf("config-%s.yml", env))
	if _, err := os.Stat(envConfigPath); err == nil {
		path = envConfigPath
	}

	viper.SetConfigFile(path)
	viper.SetConfigType("yaml")

	if err := viper.ReadInConfig(); err != nil {
		return nil, err
	}

	var config models.Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, err
	}

	return &config, nil
}
