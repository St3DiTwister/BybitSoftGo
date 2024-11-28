package checkBalance

import (
	"BybitSoft/internal/api"
	"BybitSoft/internal/config"
	"BybitSoft/internal/handler"
	"BybitSoft/internal/lib/logger"
	"BybitSoft/internal/utils"
	"encoding/json"
	"fmt"
	"github.com/gookit/slog"
	"github.com/xuri/excelize/v2"
	"math"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type AccountBalance struct {
	Email    string
	Name     string
	Balances []Balance
}

type Balance struct {
	Coin          string
	Balance       float64
	UsdEquivalent float64
}

const moduleName = "CheckBalance"

func StarterCheckBalance(tasks *[]api.RequestData, cfg *config.Config) {
	const op = "checkBalance.StarterCheckBalance"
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
	var balances []AccountBalance

	for _, task := range *tasks {

		go startCheckBalance(task, *cfg, &wg, &m, &successesCount, &balances)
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
	wg.Wait()
	slog.Info("Success:", successesCount, "/", tasksCount)

	path, err := writeExcel(balances)
	if err != nil {
		slog.Error("Cannot create excel file", fmt.Errorf("%s: %w", op, err))
		return
	}

	cmd := exec.Command("explorer", path)
	err = cmd.Start()
	if err != nil {
		slog.Error("Cannot open excel file", fmt.Errorf("%s: %w", op, err))
	}

}

func startCheckBalance(task api.RequestData, cfg config.Config, wg *sync.WaitGroup, m *sync.Mutex, success *int, balances *[]AccountBalance) {
	defer wg.Done()
	const op = "checkBalance.startCheckBalance"
	body, err := api.GetBalance(task, "SPOT", "")
	if err != nil {
		handler.OutputErr("Cannot get spot balance", task.Email, err, op)
		return
	}

	var balanceResponseSpot api.BalanceResponse
	if err = json.Unmarshal(body, &balanceResponseSpot); err != nil {
		handler.OutputErr("Cannot unmarshal balanceResponseSpot body", task.Email, err, op)
		return
	}

	err = balanceResponseSpot.CheckSuccess()
	if err != nil {
		handler.OutputErr("", task.Email, err, op)
		return
	}

	body, err = api.GetBalance(task, "FUND", "")
	if err != nil {
		handler.OutputErr("Cannot get fund balance", task.Email, err, op)
		return
	}

	var balanceResponseFund api.BalanceResponse
	if err = json.Unmarshal(body, &balanceResponseFund); err != nil {
		handler.OutputErr("Cannot unmarshal balanceResponseFund body", task.Email, err, op)
		return
	}

	err = balanceResponseFund.CheckSuccess()
	if err != nil {
		handler.OutputErr("", task.Email, err, op)
		return
	}

	body, err = api.GetTickers(task, "")
	if err != nil {
		handler.OutputErr("Cannot get ticker info", task.Email, err, op)
		return
	}

	var rawResponse api.TickerResponseRaw
	if err := json.Unmarshal(body, &rawResponse); err != nil {
		handler.OutputErr("Cannot unmarshal tickerResponse body", task.Email, err, op)
		return
	}

	var tickers []api.CoinTicker
	for _, rawTicker := range rawResponse.TickerResult.Tickers {
		tickers = append(tickers, rawTicker.ToCoinTicker())
	}

	tickerResponse := api.TickerResponse{
		CommonResponse: rawResponse.CommonResponse,
		TickerResult: api.TickerResult{
			Tickers: tickers,
		},
	}

	//var tickerResponse api.TickerResponse
	//err = json.Unmarshal(body, &tickerResponse)
	//if err != nil {
	//	handler.OutputErr("Cannot unmarshal tickerResponse body", task.Email, err, op)
	//	return
	//}

	err = tickerResponse.CheckSuccess()
	if err != nil {
		handler.OutputErr("", task.Email, err, op)
		return
	}

	accountBalance := collectBalances(
		task.Email,
		task.Name,
		balanceResponseSpot.CoinsBalance.Coins,
		balanceResponseFund.CoinsBalance.Coins,
		tickerResponse.Tickers, cfg.CheckBalance.Limit)

	m.Lock()
	*balances = append(*balances, accountBalance)
	*success += 1
	slog.Info("Success! Information about ByBit account balance is received. Email: ", task.Email)
	m.Unlock()

}

func collectBalances(email, name string, coinsSpot []api.CoinBalance, coinsFund []api.CoinBalance, tickers []api.CoinTicker, limit float64) AccountBalance {
	var accountBalance AccountBalance
	accountBalance.Email = email
	accountBalance.Name = name

	for _, coin := range coinsSpot {
		var balance Balance
		balance.Coin = coin.Coin
		balance.Balance = coin.WalletBalance
		if balance.Balance == 0 {
			continue
		}
		if balance.Coin == "USDT" {
			balance.UsdEquivalent = balance.Balance
		} else {
			for _, ticker := range tickers {
				if ticker.Symbol == balance.Coin+"USDT" {
					coinLastPrice := ticker.LastPrice
					balance.UsdEquivalent = math.Round(balance.Balance * coinLastPrice)
					break
				}
			}
		}
		if balance.UsdEquivalent >= limit {
			accountBalance.Balances = append(accountBalance.Balances, balance)
		}

	}

	for _, coin := range coinsFund {
		var balance Balance
		balance.Coin = coin.Coin
		balance.Balance = coin.WalletBalance
		if balance.Balance == 0 {
			continue
		}
		if balance.Coin == "USDT" {
			balance.UsdEquivalent = balance.Balance
		} else {
			for _, ticker := range tickers {
				if ticker.Symbol == balance.Coin+"USDT" {
					coinLastPrice := ticker.LastPrice
					balance.UsdEquivalent = math.Round(balance.Balance * coinLastPrice)
					balance.Coin = balance.Coin + "_FUND"
					break
				}
			}
		}

		if balance.UsdEquivalent >= limit {
			accountBalance.Balances = append(accountBalance.Balances, balance)
		}

	}

	return accountBalance
}

func writeExcel(balances []AccountBalance) (string, error) {
	var err error
	f := excelize.NewFile()
	defer func() {
		err = f.Close()
	}()
	index, err := f.NewSheet("Main")
	if err != nil {
		return "", err
	}
	f.SetActiveSheet(index)

	coinSet := make(map[string]bool)
	for _, balance := range balances {
		for _, coin := range balance.Balances {
			_, ok := coinSet[coin.Coin]
			if !ok {
				coinSet[coin.Coin] = true
			}
		}
	}
	coins := make([]string, 0)
	for k := range coinSet {
		coins = append(coins, k)
	}
	err = f.SetSheetRow("Main", "A1", &[]string{"Name", "Email"})
	err = f.SetSheetRow("Main", "C1", &coins)
	if err != nil {
		return "", err
	}

	sort.Slice(balances, func(i, j int) (less bool) {
		return balances[i].Name < balances[j].Name
	})

	lineNumber := 2
	var coinFind bool
	for _, balance := range balances {
		line := make([]string, 0)
		line = append(line, balance.Name)
		line = append(line, balance.Email)
		for _, v := range coins {
			coinFind = false
			for _, coin := range balance.Balances {
				if v == coin.Coin {
					b := strconv.FormatFloat(coin.Balance, 'f', -1, 64)
					line = append(line, strings.ReplaceAll(b, ".", ","))
					coinFind = true
				}
			}
			if !coinFind {
				line = append(line, "0")
			}
		}
		cell := "A" + strconv.Itoa(lineNumber)
		err = f.SetSheetRow("Main", cell, &line)
		if err != nil {
			return "", err
		}
		lineNumber++
	}
	now := time.Now()
	pathFile := "output/" + moduleName + "/" + now.Format("02.01") + "/" + strconv.Itoa(int(now.Unix())) + ".xlsx"
	if err = f.SaveAs(pathFile); err != nil {
		return "", err
	}
	absPath, err := filepath.Abs(pathFile)
	if err != nil {
		return "", err
	}
	return absPath, err
}
