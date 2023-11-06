package config

import (
	"github.com/ilyakaznacheev/cleanenv"
	"log"
	"os"
)

type Config struct {
	Thread         int          `yaml:"thread"`
	Debug          bool         `yaml:"debug"`
	Delay          int          `yaml:"delay"`
	DelayDeviation int          `yaml:"delay_deviation"`
	ProxyType      string       `yaml:"proxy_type"`
	CheckProxy     bool         `yaml:"check_proxy"`
	CheckBalance   CheckBalance `yaml:"checkBalance"`
}

type CheckBalance struct {
	Limit float64 `yaml:"limit"`
}

func MustLoad() *Config {
	configPath := "config/local.yaml"
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		log.Fatalf("config file does not exist: %s", configPath)
	}

	var cfg Config

	if err := cleanenv.ReadConfig(configPath, &cfg); err != nil {
		log.Fatalf("cannot read  config: %s", configPath)

	}

	return &cfg
}
