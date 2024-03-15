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
	Delay            float64          `yaml:"delay"`
	DelayDeviation   float64          `yaml:"delayDeviation"`
	ProxyType        string           `yaml:"proxyType"`
	CheckProxy       bool             `yaml:"checkProxy"`
	TaskShuffle      bool             `yaml:"taskShuffle"`
	CheckBalance     CheckBalance     `yaml:"checkBalance"`
	TradeTokens      TradeTokens      `yaml:"tradeTokens"`
	OrdersHistory    OrdersHistory    `yaml:"ordersHistory"`
	WithdrawTokens   WithdrawTokens   `yaml:"withdrawTokens"`
	Volume           Volume           `yaml:"volume"`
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

type OrdersHistory struct {
	CoinPair     string `yaml:"coinPair"`
	AmountOrders int    `yaml:"amountOrders"`
}

type WithdrawTokens struct {
	Coin        string  `yaml:"coin"`
	Amount      float64 `yaml:"amount"`
	AccountType string  `yaml:"accountType"`
}

type Volume struct {
	CoinPair            string  `yaml:"coinPair"`
	MinSpread           float64 `yaml:"minSpread"`
	ReductionMultiplier float64 `yaml:"reductionMultiplier"`
	TotalVolume         float64 `yaml:"totalVolume"`
	VolumeIdentifier    string  `yaml:"volumeIdentifier"`
	VolumeDeviation     float64 `yaml:"volumeDeviation"`
	MinBuyVolume        float64 `yaml:"minBuyVolume"`
	FirstTrade          float64 `yaml:"firstTrade"`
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
