package app

import (
	"BybitSoft/internal/account"
	"BybitSoft/internal/checkBalance"
	"BybitSoft/internal/config"
	"BybitSoft/internal/utils"
	"github.com/gookit/slog"
	"sync"
	"time"
)

func Starter(taskNumber string) {
	var wg sync.WaitGroup
	now := time.Now()
	cfg := config.MustLoad()
	accounts := account.InitAccounts()
	count := 0
	utils.LogCfg(*cfg)
	for _, acc := range *accounts {

		switch taskNumber {
		case "1":
			go checkBalance.StartCheckBalance(acc, *cfg, &wg)
		}

		wg.Add(1)
		if cfg.Thread == 1 {
			wg.Wait()
			if cfg.Delay != 0 {
				sleep := utils.GetTimeSleep(*cfg)
				slog.Info("Sleep: ", sleep.Seconds(), "seconds")
				time.Sleep(sleep)
			}
		} else if count%cfg.Thread == 0 {
			wg.Wait()
		}
	}
	elapsed := time.Since(now).Seconds()
	slog.Infof("Program took %v seconds \n", elapsed)
}
