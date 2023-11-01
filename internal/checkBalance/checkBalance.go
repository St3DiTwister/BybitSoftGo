package checkBalance

import (
	"BybitSoft/internal/account"
	"BybitSoft/internal/api"
	"BybitSoft/internal/commonResponse"
	"BybitSoft/internal/config"
	"BybitSoft/internal/handler"
	"BybitSoft/internal/lib/logger"
	"encoding/json"
	"fmt"
	"github.com/gookit/slog"
	"math"
	"strconv"
	"sync"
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
	Balances []Balance
}

type Balance struct {
	Coin          string
	Balance       float64
	UsdEquivalent float64
}

func StartCheckBalance(acc account.Account, cfg config.Config, wg *sync.WaitGroup) {
	defer wg.Done()
	logger.SetupModuleLogger("CheckBalance")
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
		balanceResponseSpot.CoinsBalance.Coins,
		balanceResponseFund.CoinsBalance.Coins,
		tickerResponse.Tickers)

	fmt.Println(accountBalance)
	slog.Info("Success! Information about ByBit account balance is received. Email: ", acc.Email)

}

func collectBalances(email string, coinsSpot []CoinBalance, coinsFund []CoinBalance, tickers []CoinTicker) AccountBalance {
	var accountBalance AccountBalance
	accountBalance.Email = email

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

		accountBalance.Balances = append(accountBalance.Balances, balance)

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

		accountBalance.Balances = append(accountBalance.Balances, balance)

	}

	return accountBalance
}
