package tradeVolume

import (
	"BybitSoft/internal/api"
	"BybitSoft/internal/config"
	"BybitSoft/internal/lib/logger"
	"BybitSoft/internal/tradeVolume/ws"
	"BybitSoft/internal/utils"
	"github.com/gookit/slog"
	"log"
	"time"
)

const moduleName = "TradeVolume"

func StarterTradeVolume(tasks *[]api.RequestData, cfg *config.Config) {

	count := 0
	logger.SetupModuleLogger(moduleName, cfg.Debug)
	tasksCount := len(*tasks)

	slog.Info("App is running")
	slog.Info("Total account:", tasksCount)
	slog.Info("Task:\t", moduleName, "Type:", cfg.TradeTokens.Side)
	utils.LogCfg(*cfg)

	successesCount := 0

	for _, task := range *tasks {

		startTradeTokens(task, *cfg, &successesCount)
		count += 1

		if cfg.Delay != 0 && successesCount != tasksCount-1 {
			sleep := utils.GetTimeSleep(*cfg)
			slog.Info("Sleep: ", sleep.Seconds(), "seconds")
			time.Sleep(sleep)

		}
		slog.Info("Success:", successesCount, "/", tasksCount)
	}
}

func startTradeTokens(task api.RequestData, cfg config.Config, success *int) {
	wsCfg := &ws.Configuration{
		Addr:          ws.HostReal,
		Proxy:         task.Proxy,
		AutoReconnect: true,
		DebugMode:     false,
	}
	b := ws.New(wsCfg)
	b.Subscribe(ws.WSOrderBookL1 + ".BTCUSDT")
	b.On(ws.WSOrderBookL1, handleOrderBook)
	b.Start()
	forever := make(chan struct{})
	<-forever
}

func handleOrderBook(symbol string, data ws.OrderBook) {
	log.Printf("handleOrderBook %v/%v", symbol, data)
}
