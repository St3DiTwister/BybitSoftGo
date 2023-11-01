package utils

import (
	"BybitSoft/internal/config"
	"encoding/json"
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
	empJSON, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		log.Fatalf(err.Error())
	}
	log.Printf("\n\nConfig: \n %s\n", string(empJSON))
}
