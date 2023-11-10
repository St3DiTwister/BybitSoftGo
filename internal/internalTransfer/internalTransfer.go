package internalTransfer

import (
	"BybitSoft/internal/api"
	"BybitSoft/internal/config"
	"BybitSoft/internal/handler"
	"BybitSoft/internal/lib/logger"
	"BybitSoft/internal/utils"
	"encoding/json"
	"errors"
	"github.com/gookit/slog"
	"sync"
	"time"
)

const moduleName = "InternalTransfer"

func StarterInternalTransfer(tasks *[]api.RequestData, cfg *config.Config) {
	const op = "internalTransfer.StarterInternalTransfer"
	var wg sync.WaitGroup
	var m sync.Mutex

	count := 0
	logger.SetupModuleLogger(moduleName, cfg.Debug)
	tasksCount := len(*tasks)

	slog.Info("App is running")
	slog.Info("Total account:", tasksCount)
	slog.Info("Task:\t", moduleName)
	utils.LogCfg(*cfg)

	successesCount := 0

	for _, task := range *tasks {

		go startInternalTransfer(task, *cfg, &wg, &m, &successesCount)
		count += 1

		wg.Add(1)
		if cfg.Thread == 1 {
			wg.Wait()
			if cfg.Delay != 0 {
				sleep := utils.GetTimeSleep(*cfg)
				slog.Info("Sleep: ", sleep.Seconds(), "seconds")
				time.Sleep(sleep)
			}
		} else if count%cfg.Thread == 0 || (tasksCount == count && count < cfg.Thread) {
			wg.Wait()
		}
	}
	slog.Info("Success:", successesCount, "/", tasksCount)
}

func startInternalTransfer(task api.RequestData, cfg config.Config, wg *sync.WaitGroup, m *sync.Mutex, success *int) {
	defer wg.Done()
	const op = "internalTransfer.startInternalTransfer"

	var body []byte
	var err error
	if cfg.InternalTransfer.From == "SPOT" {
		body, err = api.GetBalance(task, "SPOT", cfg.InternalTransfer.Coin)
		if err != nil {
			handler.OutputErr("Cannot get spot balance", task.Email, err, op)
			return
		}
	} else {
		body, err = api.GetBalance(task, "FUND", cfg.InternalTransfer.Coin)
		if err != nil {
			handler.OutputErr("Cannot get fund balance", task.Email, err, op)
			return
		}
	}

	var balanceResponse api.BalanceResponse
	if err = json.Unmarshal(body, &balanceResponse); err != nil {
		handler.OutputErr("Cannot unmarshal balanceResponse body", task.Email, err, op)
		return
	}

	err = balanceResponse.CheckSuccess()
	if err != nil {
		handler.OutputErr("", task.Email, err, op)
		return
	}
	var amount float64
	if len(balanceResponse.CoinsBalance.Coins) > 0 {
		amount = balanceResponse.CoinsBalance.Coins[0].TransferBalance
	}

	if amount == 0 {
		err = errors.New("amount is 0")
		handler.OutputErr("The amount of the token is 0", task.Email, err, op)
		return
	}

	body, err = api.InternalTransfer(task, cfg.InternalTransfer.Coin, cfg.InternalTransfer.From, cfg.InternalTransfer.To, amount)
	if err != nil {
		handler.OutputErr("", task.Email, err, op)
		return
	}

	var internalTransferResponse api.InternalTransferResponse
	if err = json.Unmarshal(body, &internalTransferResponse); err != nil {
		handler.OutputErr("Cannot unmarshal internalTransferResponse body", task.Email, err, op)
		return
	}

	err = internalTransferResponse.CheckSuccess()
	if err != nil {
		handler.OutputErr("", task.Email, err, op)
		return
	}

	if internalTransferResponse.TransferId != "" {
		m.Lock()
		*success += 1
		slog.Info("Success!", amount, cfg.InternalTransfer.Coin, "have been successfully transferred from",
			cfg.InternalTransfer.From, "to", cfg.InternalTransfer.To+".", "Email: ", task.Email)
		m.Unlock()
	}
}
