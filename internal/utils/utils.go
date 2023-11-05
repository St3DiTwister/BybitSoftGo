package utils

import (
	"BybitSoft/internal/config"
	"encoding/json"
	"github.com/gookit/slog"
	"log"
	"math/rand"
	"time"
)

func GetTimeSleep(cfg config.Config) time.Duration {
	timeSleep := float64(cfg.Delay)
	r := rand.Float64() * float64(cfg.DelayDeviation)
	timeSleep = timeSleep - r
	return time.Duration(timeSleep) * time.Second
}

func LogCfg(cfg config.Config) {
	empJSON, err := json.MarshalIndent(cfg, "\t\t\t\t  ", "  ")
	if err != nil {
		log.Fatalf(err.Error())
	}
	slog.Printf("Config: \n\t\t\t\t  %s\n", string(empJSON))
}
