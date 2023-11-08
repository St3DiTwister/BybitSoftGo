package tradeTokens

import (
	"BybitSoft/internal/api"
	"BybitSoft/internal/config"
	"BybitSoft/internal/handler"
	"BybitSoft/internal/lib/logger"
	"BybitSoft/internal/utils"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/gookit/slog"
	"strings"
	"sync"
	"time"
)

const moduleName = "TradeTokens"

func StarterTradeTokens(tasks *[]api.RequestData, cfg *config.Config) {
	var wg sync.WaitGroup
	var m sync.Mutex

	count := 0
	logger.SetupModuleLogger(moduleName, cfg.Debug)
	tasksCount := len(*tasks)

	slog.Info("App is running")
	slog.Info("Total account:", tasksCount)
	slog.Info("Task:\t", moduleName, "Type:", cfg.TradeTokens.Side)
	utils.LogCfg(*cfg)

	successesCount := 0

	for _, task := range *tasks {

		go startTradeTokens(task, *cfg, &wg, &m, &successesCount)
		count += 1

		wg.Add(1)
		if cfg.Thread == 1 {
			wg.Wait()
			if cfg.Delay != 0 && successesCount != tasksCount-1 {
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

func startTradeTokens(task api.RequestData, cfg config.Config, wg *sync.WaitGroup, m *sync.Mutex, success *int) {
	defer wg.Done()
	const op = "tradeTokens.startTradeTokens"
	var Give, Get string
	if cfg.TradeTokens.Side == "SELL" {
		Give = cfg.TradeTokens.TradeCoin
		Get = cfg.TradeTokens.Stable
	} else {
		Give = cfg.TradeTokens.Stable
		Get = cfg.TradeTokens.TradeCoin
	}
	fmt.Println(Give, Get)

	symbolInfo, err := getSymbols(task, strings.ReplaceAll(cfg.TradeTokens.CoinPair, "-", ""))
	if err != nil {
		return
	}
	fmt.Println(symbolInfo)
	balance, err := getBalance(task, Give)
	if err != nil {
		return
	}

	fmt.Println(balance)

	m.Lock()
	*success += 1
	//slog.Info("Success! Information about ByBit account balance is received. Email: ", task.Email)
	m.Unlock()
}

func getBalance(task api.RequestData, Give string) (float64, error) {
	const op = "tradeTokens.getBalance"

	body, err := api.GetBalanceSpot(task, Give)
	if err != nil {
		handler.OutputErr("Cannot get spot balance", task.Email, err, op)
		return 0, err
	}

	var balanceResponseSpot api.BalanceResponse
	if err = json.Unmarshal(body, &balanceResponseSpot); err != nil {
		handler.OutputErr("Cannot unmarshal balanceResponseSpot body", task.Email, err, op)
		return 0, err
	}

	err = balanceResponseSpot.CheckSuccess()
	if err != nil {
		handler.OutputErr("", task.Email, err, op)
		return 0, err
	}
	if len(balanceResponseSpot.CoinsBalance.Coins) > 0 {
		return balanceResponseSpot.CoinsBalance.Coins[0].WalletBalance, nil
	} else {
		return 0, nil
	}

}

func getSellPrice(task api.RequestData, cfg config.Config) (float64, error) {
	const op = "tradeTokens.getSellPrice"
	body, err := api.GetTickers(task, strings.ReplaceAll(cfg.TradeTokens.CoinPair, "-", ""))
	if err != nil {
		handler.OutputErr("Cannot get ticker info", task.Email, err, op)
		return 0, err
	}

	var tickerResponse api.TickerResponse
	err = json.Unmarshal(body, &tickerResponse)
	if err != nil {
		handler.OutputErr("Cannot unmarshal tickerResponse body", task.Email, err, op)
		return 0, err
	}

	err = tickerResponse.CheckSuccess()
	if err != nil {
		handler.OutputErr("", task.Email, err, op)
		return 0, err
	}

	return tickerResponse.Tickers[0].Bid1Price, nil
}

func placeOrder(task api.RequestData, cfg config.Config, qty, price float64) (string, error) {
	const op = "tradeTokens.placeOrder"
	symbol := strings.ReplaceAll(cfg.TradeTokens.CoinPair, "-", "")
	body, err := api.PlaceOrder(task, symbol, cfg.TradeTokens.Side, "LIMIT", qty, price)
	if err != nil {
		handler.OutputErr("Cannot place order", task.Email, err, op)
		return "", err
	}

	var placeOrderResponse api.PlaceOrderResponse
	err = json.Unmarshal(body, &placeOrderResponse)
	if err != nil {
		handler.OutputErr("Cannot unmarshal placeOrderResponse body", task.Email, err, op)
		return "", err
	}
	err = placeOrderResponse.CheckSuccess()
	if err != nil {
		handler.OutputErr("", task.Email, err, op)
		return "", err
	}

	return placeOrderResponse.OrderId, nil
}

func getSymbols(task api.RequestData, symbolName string) (api.Symbol, error) {
	const op = "tradeTokens.getSymbols"
	body, err := api.GetSymbols(task)
	if err != nil {
		handler.OutputErr("Cannot get symbols", task.Email, err, op)
		return api.Symbol{}, err
	}

	var symbolsResponse api.SymbolsResponse
	err = json.Unmarshal(body, &symbolsResponse)
	if err != nil {
		handler.OutputErr("", task.Email, err, op)
		return api.Symbol{}, err
	}
	err = symbolsResponse.CheckSuccess()
	if err != nil {
		handler.OutputErr("", task.Email, err, op)
		return api.Symbol{}, err
	}

	for _, symbol := range symbolsResponse.Symbols {
		if symbol.Name == symbolName {
			return symbol, nil
		}
	}
	err = errors.New("not find symbols info")
	handler.OutputErr("", task.Email, err, op)
	return api.Symbol{}, err
}
