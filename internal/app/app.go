package app

import (
	"BybitSoft/internal/account"
	"BybitSoft/internal/api"
	"BybitSoft/internal/checkBalance"
	"BybitSoft/internal/config"
	"BybitSoft/internal/handler"
	"BybitSoft/internal/internalTransfer"
	"BybitSoft/internal/lib/logger"
	"BybitSoft/internal/ordersHistory"
	"BybitSoft/internal/storage"
	"BybitSoft/internal/storage/sqlite"
	"BybitSoft/internal/tradeTokens"
	"BybitSoft/internal/tradeVolume"
	"BybitSoft/internal/utils"
	"BybitSoft/internal/withdrawTokens"
	"errors"
	"fmt"
	"github.com/gookit/slog"
	"math/rand"
	"os"
	"time"
)

var (
	cfg   *config.Config
	tasks []api.RequestData
)

const moduleName = "app"
const appVersion = "v1.0"

func Starter(taskNumber string) {
	now := time.Now()
	cfg = config.MustLoad()
	switch taskNumber {
	case "1":
		checkBalance.StarterCheckBalance(&tasks, cfg)
	case "2":
		cfg.TradeTokens.Side = "Sell"
		tradeTokens.StarterTradeTokens(&tasks, cfg)
	case "3":
		cfg.TradeTokens.Side = "Buy"
		tradeTokens.StarterTradeTokens(&tasks, cfg)
	case "4":
		ordersHistory.StarterOrdersHistory(&tasks, cfg)
	case "5":
		withdrawTokens.StarterWithdrawTokens(&tasks, cfg)
	case "6":
		tradeVolume.StarterTradeVolume(&tasks, cfg)
	case "7":
		cfg.InternalTransfer.From = "FUND"
		cfg.InternalTransfer.To = "SPOT"
		internalTransfer.StarterInternalTransfer(&tasks, cfg)
	case "8":
		cfg.InternalTransfer.From = "SPOT"
		cfg.InternalTransfer.To = "FUND"
		internalTransfer.StarterInternalTransfer(&tasks, cfg)

	}

	elapsed := time.Since(now).Seconds()
	slog.Infof("Program took %v seconds \n", elapsed)
}

func Init() {
	const op = "app.Init"
	if !utils.CheckAccess() {
		os.Exit(2)
	}
	//if mysql.NewVersionExists(appVersion) {
	//	slog.Error("The current version is outdated. I'm trying to download a new version. If the new version does not appear, install it yourself.")
	//	fmt.Scan()
	//	os.Exit(0)
	//}
	now := time.Now()
	cfg = config.MustLoad()
	accounts := account.InitAccounts()

	logger.SetupModuleLogger(moduleName, cfg.Debug)
	slog.Info("Start of account initialization")

	sql, err := sqlite.New()
	if err != nil {
		slog.Error("Failed to initialization storage", fmt.Errorf("%s: %w", op, err))
	} else {
		for i, acc := range accounts {
			accountType, err := sql.GetAccountType(acc.Email)
			if !errors.Is(err, storage.ErrAccountNotFound) && err != nil {
				handler.OutputErr("Cannot get account type from storage", acc.Email, err, op)
			}
			accounts[i].Type = accountType
		}
	}

	for _, acc := range accounts {
		requestData, err := api.NewRequestData(acc, *cfg, sql)
		if err != nil {
			handler.OutputErr("Cannot get member type", acc.Email, err, op)
			continue
		}
		tasks = append(tasks, requestData)
	}
	if cfg.TaskShuffle {
		rand.Shuffle(len(tasks), func(i, j int) {
			tasks[i], tasks[j] = tasks[j], tasks[i]
		})
	}

	elapsed := time.Since(now).Seconds()
	slog.Infof("Initialization took %v seconds \n", elapsed)
}
