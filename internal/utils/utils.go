package utils

import (
	"BybitSoft/internal/config"
	"encoding/json"
	"fmt"
	"github.com/gookit/slog"
	"log"
	"math"
	"math/rand"
	"strconv"
	"strings"
	"time"
)

func GetTimeSleep(cfg config.Config) time.Duration {
	timeSleep := cfg.Delay
	r := rand.Float64() * cfg.DelayDeviation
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

func TruncFloat(f float64, precision int) (float64, error) {
	floatBits := 64
	if math.IsNaN(f) || math.IsInf(f, 1) || math.IsInf(f, -1) {
		return 0, fmt.Errorf("bad float val %f", f)
	}
	fTruncStr := strconv.FormatFloat(f, 'f', precision+1, floatBits)
	fTruncStr = fTruncStr[:len(fTruncStr)-1]
	fTrunc, err := strconv.ParseFloat(fTruncStr, floatBits)
	if err != nil {
		return 0, err
	}
	return fTrunc, nil
}

func GetPrecision(number float64) int {
	numberStr := strconv.FormatFloat(number, 'f', -1, 64)
	var precision int
	if len(strings.Split(numberStr, ".")) == 1 {
		precision = 0
	} else {
		precision = len(strings.Split(numberStr, ".")[1])
	}

	return precision
}

func RandFloat(min, max float64) float64 {
	random := min + rand.Float64()*(max-min)
	precision := GetPrecision(max)
	random, err := TruncFloat(random, precision)
	if err != nil {
		return 0
	}
	return random
}

func CastToFloat64(num string) float64 {
	res, err := strconv.ParseFloat(num, 64)
	if err != nil {
		return 0
	}
	return res
}

func CastToString(num float64) string {
	return strconv.FormatFloat(num, 'f', -1, 64)
}
