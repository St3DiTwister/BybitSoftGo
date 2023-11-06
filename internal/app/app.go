package app

import (
	"BybitSoft/internal/account"
	"BybitSoft/internal/api"
	"BybitSoft/internal/checkBalance"
	"BybitSoft/internal/config"
	"BybitSoft/internal/handler"
	"BybitSoft/internal/lib/logger"
	"BybitSoft/internal/storage"
	"BybitSoft/internal/storage/sqlite"
	"errors"
	"github.com/gookit/slog"
	"time"
)

var (
	cfg   *config.Config
	tasks []api.RequestData
)

const moduleName = "app"

func Starter(taskNumber string) {
	now := time.Now()

	switch taskNumber {
	case "1":
		checkBalance.StartCheckBalance(&tasks, cfg)
	}

	elapsed := time.Since(now).Seconds()
	slog.Infof("Program took %v seconds \n", elapsed)
}

func Init() {
	now := time.Now()
	cfg = config.MustLoad()
	accounts := account.InitAccounts()

	logger.SetupModuleLogger(moduleName, cfg.Debug)
	slog.Info("Start of account initialization")

	sql, err := sqlite.New()
	if err != nil {
		slog.Error("Failed to initialization storage", err)
	} else {
		for i, acc := range accounts {
			accountType, err := sql.GetAccountType(acc.Email)
			if !errors.Is(err, storage.ErrAccountExists) && err != nil {
				handler.OutputErr("Cannot get account type", acc.Email, err)
			}
			accounts[i].Type = accountType
		}
	}

	for _, acc := range accounts {
		requestData, err := api.NewRequestData(acc, *cfg, sql)
		if err != nil {
			handler.OutputErr("Cannot get member type", acc.Email, err)
			continue
		}
		tasks = append(tasks, requestData)
	}

	elapsed := time.Since(now).Seconds()
	slog.Infof("Initialization took %v seconds \n", elapsed)
}
