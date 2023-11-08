package config

import (
	"github.com/ilyakaznacheev/cleanenv"
	"log"
	"os"
	"strings"
)

type Config struct {
	Thread           int              `yaml:"thread"`
	Debug            bool             `yaml:"debug"`
	Delay            int              `yaml:"delay"`
	DelayDeviation   int              `yaml:"delay_deviation"`
	ProxyType        string           `yaml:"proxy_type"`
	CheckProxy       bool             `yaml:"check_proxy"`
	CheckBalance     CheckBalance     `yaml:"checkBalance"`
	TradeTokens      TradeTokens      `yaml:"tradeTokens"`
	InternalTransfer InternalTransfer `yaml:"internalTransfer"`
}

type CheckBalance struct {
	Limit float64 `yaml:"limit"`
}

type TradeTokens struct {
	CoinPair        string  `yaml:"coinPair"`
	PercentListing  float64 `yaml:"percentListing"`
	Amount          float64 `yaml:"amount"`
	AmountDeviation float64 `yaml:"amountDeviation"`
	TradeCoin       string
	Stable          string
	Side            string
}

type InternalTransfer struct {
	Coin string `yaml:"coin"`
	From string
	To   string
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

	coinPairSplit := strings.Split(cfg.TradeTokens.CoinPair, "-")
	cfg.TradeTokens.TradeCoin = coinPairSplit[0]
	cfg.TradeTokens.Stable = coinPairSplit[1]

	return &cfg
}
