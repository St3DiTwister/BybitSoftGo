package app

import (
	"BybitSoft/internal/account"
	"BybitSoft/internal/checkBalance"
	"BybitSoft/internal/config"
	"github.com/gookit/slog"
	"time"
)

func Starter(taskNumber string) {
	now := time.Now()
	cfg := config.MustLoad()
	accounts := account.InitAccounts()

	switch taskNumber {
	case "1":
		checkBalance.StartCheckBalance(accounts, cfg)
	}

	elapsed := time.Since(now).Seconds()
	slog.Infof("Program took %v seconds \n", elapsed)
}
