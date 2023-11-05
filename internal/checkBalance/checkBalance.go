package checkBalance

import (
	"BybitSoft/internal/account"
	"BybitSoft/internal/api"
	"BybitSoft/internal/commonResponse"
	"BybitSoft/internal/config"
	"BybitSoft/internal/handler"
	"BybitSoft/internal/lib/logger"
	"BybitSoft/internal/utils"
	"encoding/json"
	"github.com/gookit/slog"
	"github.com/xuri/excelize/v2"
	"math"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"sync"
	"time"
)

type BalanceResponse struct {
	commonResponse.CommonResponse `json:",inline"`
	CoinsBalance                  CoinsBalance `json:"result"`
}

type CoinsBalance struct {
	Coins []CoinBalance `json:"balance"`
}

type CoinBalance struct {
	Coin            string `json:"coin"`
	TransferBalance string `json:"transferBalance"`
	WalletBalance   string `json:"walletBalance"`
	Bonus           string `json:"bonus"`
}

type TickerResponse struct {
	commonResponse.CommonResponse `json:",inline"`
	Ticker                        `json:"result"`
}

type Ticker struct {
	Tickers []CoinTicker `json:"list"`
}

type CoinTicker struct {
	Symbol    string `json:"symbol"`
	LastPrice string `json:"lastPrice"`
}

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

func StartCheckBalance(accounts *[]account.Account, cfg *config.Config) {
	var wg sync.WaitGroup
	var m sync.Mutex

	count := 0
	logger.SetupModuleLogger(moduleName, cfg.Debug)
	tasksCount := len(*accounts)

	slog.Info("App is running")
	slog.Info("Total accounts:", tasksCount)
	slog.Info("Task:\t", moduleName)
	utils.LogCfg(*cfg)

	successesCount := 0
	var balances []AccountBalance
	// TODO: Инициализация аккаунтов во время запуска софта

	for _, acc := range *accounts {

		go checkBalance(acc, *cfg, &wg, &m, &successesCount, &balances)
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

	path, err := writeExcel(balances)
	if err != nil {
		slog.Error("Cannot create excel file", err)
		return
	}

	cmd := exec.Command("cmd", "/"+string(path[0]), "start", path)
	err = cmd.Start()
	if err != nil {
		slog.Error("Cannot open excel file", err)
	}

}

func checkBalance(acc account.Account, cfg config.Config, wg *sync.WaitGroup, m *sync.Mutex, success *int, balances *[]AccountBalance) {
	defer wg.Done()
	requestData, err := api.NewRequestData(acc, cfg)

	if err != nil {
		handler.OutputErr("Cannot get member type", acc.Email, err)
		return
	}

	body, err := api.GetBalanceSpot(requestData)
	if err != nil {
		handler.OutputErr("Cannot get spot balance", acc.Email, err)
		return
	}

	var balanceResponseSpot BalanceResponse
	if err = json.Unmarshal(body, &balanceResponseSpot); err != nil {
		handler.OutputErr("Cannot unmarshal balanceResponseSpot body", acc.Email, err)
		return
	}

	err = balanceResponseSpot.CheckSuccess()
	if err != nil {
		handler.OutputErr("", acc.Email, err)
		return
	}

	body, err = api.GetBalanceFund(requestData)
	if err != nil {
		handler.OutputErr("Cannot get fund balance", acc.Email, err)
		return
	}

	var balanceResponseFund BalanceResponse
	if err = json.Unmarshal(body, &balanceResponseFund); err != nil {
		handler.OutputErr("Cannot unmarshal balanceResponseFund body", acc.Email, err)
		return
	}

	err = balanceResponseFund.CheckSuccess()
	if err != nil {
		handler.OutputErr("", acc.Email, err)
		return
	}

	body, err = api.GetTickers(requestData)
	if err != nil {
		handler.OutputErr("Cannot get ticker info", acc.Email, err)
		return
	}

	var tickerResponse TickerResponse
	err = json.Unmarshal(body, &tickerResponse)
	if err != nil {
		handler.OutputErr("Cannot unmarshal tickerResponse body", acc.Email, err)
		return
	}

	err = tickerResponse.CheckSuccess()
	if err != nil {
		handler.OutputErr("", acc.Email, err)
		return
	}

	accountBalance := collectBalances(
		acc.Email,
		acc.Name,
		balanceResponseSpot.CoinsBalance.Coins,
		balanceResponseFund.CoinsBalance.Coins,
		tickerResponse.Tickers, cfg.CheckBalance.Limit)

	m.Lock()
	*balances = append(*balances, accountBalance)
	*success += 1
	m.Unlock()

	slog.Info("Success! Information about ByBit account balance is received. Email: ", acc.Email)

}

func collectBalances(email, name string, coinsSpot []CoinBalance, coinsFund []CoinBalance, tickers []CoinTicker, limit float64) AccountBalance {
	var accountBalance AccountBalance
	accountBalance.Email = email
	accountBalance.Name = name

	for _, coin := range coinsSpot {
		var balance Balance
		balance.Coin = coin.Coin
		balance.Balance, _ = strconv.ParseFloat(coin.WalletBalance, 64)
		if balance.Balance == 0 {
			continue
		}
		if balance.Coin == "USDT" {
			balance.UsdEquivalent = balance.Balance
		} else {
			for _, ticker := range tickers {
				if ticker.Symbol == balance.Coin+"USDT" {
					coinLastPrice, _ := strconv.ParseFloat(ticker.LastPrice, 64)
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
		balance.Balance, _ = strconv.ParseFloat(coin.WalletBalance, 64)
		if balance.Balance == 0 {
			continue
		}
		if balance.Coin == "USDT" {
			balance.UsdEquivalent = balance.Balance
		} else {
			for _, ticker := range tickers {
				if ticker.Symbol == balance.Coin+"USDT" {
					coinLastPrice, _ := strconv.ParseFloat(ticker.LastPrice, 64)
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
	for k, _ := range coinSet {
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
					line = append(line, strconv.FormatFloat(coin.Balance, 'f', -1, 64))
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
