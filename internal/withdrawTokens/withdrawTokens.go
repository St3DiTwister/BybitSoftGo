package withdrawTokens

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
	"strconv"
	"sync"
	"time"
)

const moduleName = "WithdrawTokens"

var coinInfoResponse api.CoinInfoResponse
var chains = make(map[string]api.CoinInfoChains)
var selectedChain string

func StarterWithdrawTokens(tasks *[]api.RequestData, cfg *config.Config) {
	const op = "withdrawTokens.StarterWithdrawTokens"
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
	var totalWithdrawn float64

	for _, task := range *tasks {

		go startWithdrawTokens(task, *cfg, &wg, &m, &successesCount, &totalWithdrawn)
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
	slog.Info("Total withdrawn: ", totalWithdrawn, cfg.WithdrawTokens.Coin)
	slog.Info("Success:", successesCount, "/", tasksCount)

}

func startWithdrawTokens(task api.RequestData, cfg config.Config, wg *sync.WaitGroup, m *sync.Mutex, success *int, totalWithdrawn *float64) {
	defer wg.Done()
	const op = "withdrawTokens.startWithdrawTokens"
	var err error
	if selectedChain == "" {
		_, err = coinWithdrawInfo(task, cfg)
		if err != nil {
			return
		}

		for name, chain := range chains {
			fmt.Println("Type network: " + chain.ChainType + " | Name network: " + name)
		}
	choiceLoop:
		for {
			fmt.Println("Enter the name of the network to withdraw")
			_, err = fmt.Scanln(&selectedChain)
			if err != nil {
				fmt.Println("Network entered incorrectly.")
				continue
			}
			for name := range chains {
				if name == selectedChain {
					break choiceLoop
				}
			}
			fmt.Println("Network entered incorrectly.")
		}
	}

	body, err := api.GetBalance(task, cfg.WithdrawTokens.AccountType, cfg.WithdrawTokens.Coin)
	if err != nil {
		handler.OutputErr("Cannot get balance", task.Email, err, op)
		return
	}

	var balanceResponse api.BalanceResponse
	if err = json.Unmarshal(body, &balanceResponse); err != nil {
		handler.OutputErr("Cannot unmarshal balanceResponseSpot body", task.Email, err, op)
		return
	}

	err = balanceResponse.CheckSuccess()
	if err != nil {
		handler.OutputErr("", task.Email, err, op)
		return
	}

	balance := balanceResponse.CoinsBalance.Coins[0].TransferBalance
	withdrawMin, _ := strconv.ParseFloat(chains[selectedChain].WithdrawMin, 64)
	if withdrawMin > balance {
		err = errors.New("the token balance is less than the minimum withdrawal")
		handler.OutputErr("Balance: "+strconv.FormatFloat(balance, 'f', -1, 64)+
			". Withdraw min: "+chains[selectedChain].WithdrawMin+
			".", task.Email, err, op)
		return
	}

	withdrawFee, _ := strconv.ParseFloat(chains[selectedChain].WithdrawFee, 64)
	amount := balance - withdrawFee

	minAccuracy, _ := strconv.Atoi(chains[selectedChain].MinAccuracy)
	amount, _ = utils.TruncFloat(amount, minAccuracy)

	body, err = api.WithdrawToken(task,
		cfg.WithdrawTokens.Coin,
		chains[selectedChain].Chain,
		task.AddressWithdraw,
		strconv.FormatFloat(amount, 'f', -1, 64),
		cfg.WithdrawTokens.AccountType)
	if err != nil {
		handler.OutputErr("Cannot make a withdraw", task.Email, err, op)
		return
	}

	var withdrawResponse api.WithdrawTokenResponse
	err = json.Unmarshal(body, &withdrawResponse)
	if err != nil {
		handler.OutputErr("Cannot unmarshal withdrawResponse body", task.Email, err, op)
		return
	}
	err = withdrawResponse.CheckSuccess()
	if err != nil {
		handler.OutputErr("", task.Email, err, op)
		return
	}

	if withdrawResponse.WithdrawTokenResult.Id == "" {
		err = errors.New("failed to create an withdrawal request")
		handler.OutputErr("Failed to create an withdrawal request", task.Email, err, op)
		return
	}

	m.Lock()
	*success += 1
	*totalWithdrawn += amount
	slog.Info("Success! Withdrew", strconv.FormatFloat(amount, 'f', -1, 64), cfg.WithdrawTokens.Coin, "Email: ", task.Email)
	m.Unlock()
}

func coinWithdrawInfo(task api.RequestData, cfg config.Config) (bool, error) {
	const op = "withdrawToken.coinWithdrawInfo"
	body, err := api.CoinInfo(task, cfg.WithdrawTokens.Coin)
	if err != nil {
		handler.OutputErr("Cannot get coin info", task.Email, err, op)
		return false, err
	}

	err = json.Unmarshal(body, &coinInfoResponse)
	if err != nil {
		handler.OutputErr("Cannot unmarshal coinInfoResponse body", task.Email, err, op)
		return false, err
	}

	for _, chain := range coinInfoResponse.CoinsInfoResult.CoinsInfo[0].Chains {
		chains[chain.Chain] = chain
	}

	return true, nil
}
