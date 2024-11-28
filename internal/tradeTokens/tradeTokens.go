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
	totalOrdersValue := 0.0
	logger.SetupModuleLogger(moduleName, cfg.Debug)
	tasksCount := len(*tasks)

	slog.Info("App is running")
	slog.Info("Total account:", tasksCount)
	slog.Info("Task:\t", moduleName, "Type:", cfg.TradeTokens.Side)
	utils.LogCfg(*cfg)

	successesCount := 0

	for _, task := range *tasks {

		go startTradeTokens(task, *cfg, &wg, &m, &successesCount, &totalOrdersValue)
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
	wg.Wait()
	if cfg.TradeTokens.Side == "Sell" {
		slog.Info("Total revenue: ", totalOrdersValue, cfg.TradeTokens.Stable)
	} else {
		slog.Info("Total amount of purchase: ", totalOrdersValue, cfg.TradeTokens.TradeCoin)
	}

	slog.Info("Success:", successesCount, "/", tasksCount)
}

func startTradeTokens(task api.RequestData, cfg config.Config, wg *sync.WaitGroup, m *sync.Mutex, success *int, totalOrdersValue *float64) {
	defer wg.Done()
	const op = "tradeTokens.startTradeTokens"
	var Give, Get string
	if cfg.TradeTokens.Side == "Sell" {
		Give = cfg.TradeTokens.TradeCoin
		Get = cfg.TradeTokens.Stable
	} else {
		Give = cfg.TradeTokens.Stable
		Get = cfg.TradeTokens.TradeCoin
	}

	symbolInfo, err := getSymbols(task, strings.ReplaceAll(cfg.TradeTokens.CoinPair, "-", ""))
	if err != nil {
		return
	}

	attempt := 0
	var order api.Order
	for attempt < 3 {
		attempt += 1

		balance := cfg.TradeTokens.Amount
		if balance == 0 {
			balance, err = getBalance(task, Give)
			if err != nil {
				return
			}
		}

		if balance < symbolInfo.MinTradeQty {
			err = errors.New("the balance is insufficient for the trade")
			handler.OutputErr("The balance is less than the minimum trade amount.", task.Email, err, op)
			return
		}

		sellPrice, err := getSellPrice(task, cfg)
		if err != nil {
			return
		}
		if cfg.TradeTokens.Side == "Sell" {
			sellPrice = sellPrice - (sellPrice * cfg.TradeTokens.PercentListing)
		} else {
			sellPrice = sellPrice + (sellPrice * cfg.TradeTokens.PercentListing)
		}

		pricePrecision := utils.GetPrecision(symbolInfo.MinPricePrecision)
		sellPrice, _ = utils.TruncFloat(sellPrice, pricePrecision)

		if cfg.TradeTokens.AmountDeviation != 0 {
			var amountDeviation float64
			amountDeviation = utils.RandFloat(0, cfg.TradeTokens.AmountDeviation)
			balance -= amountDeviation
		}

		var qty float64
		if cfg.TradeTokens.Side == "Sell" {
			qty = balance
		} else {
			qty = balance / sellPrice
		}

		qtyPrecision := utils.GetPrecision(symbolInfo.BasePrecision)
		qty, _ = utils.TruncFloat(qty, qtyPrecision)
		orderId, err := placeOrder(task, cfg, qty, sellPrice)
		if err != nil {
			return
		}

		order, err = getOrderById(task, orderId)
		if err != nil {
			continue
		}

		if order.OrderStatus != "Filled" {
			_, err := cancelOrder(task, orderId)
			if err != nil {
				continue
			}
		}

		break
	}

	if attempt == 3 {
		err := errors.New("3 attempts were made, the transaction failed")
		handler.OutputErr("Failed to execute the trade", task.Email, err, op)
		return
	}

	var message string
	if order.CumExecValue == "" {
		order.CumExecValue = utils.CastToString(utils.CastToFloat64(order.CumExecQty) * utils.CastToFloat64(order.AvgPrice))
	}
	if cfg.TradeTokens.Side == "Sell" {
		message = fmt.Sprint("Sold ", order.CumExecQty, " "+Give, " at ", order.AvgPrice, " "+Give+". Revenue: ", order.CumExecValue, Get+".")
	} else {
		message = fmt.Sprint("Bought ", order.CumExecQty, " "+Get, " at ", order.AvgPrice, " "+Get+". Amount of purchase: ", order.CumExecValue, Give+".")
	}

	m.Lock()
	*success += 1
	*totalOrdersValue += utils.CastToFloat64(order.CumExecValue)
	slog.Info("Success!", message, "Email:", task.Email)
	m.Unlock()
}

func getBalance(task api.RequestData, Give string) (float64, error) {
	const op = "tradeTokens.getBalance"

	body, err := api.GetBalance(task, "SPOT", Give)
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

	var rawResponse api.TickerResponseRaw
	if err := json.Unmarshal(body, &rawResponse); err != nil {
		handler.OutputErr("Cannot unmarshal tickerResponse body", task.Email, err, op)
		return 0, err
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
	//	return 0, err
	//}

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
	body, err := api.PlaceOrder(task, symbol, cfg.TradeTokens.Side, "Limit", qty, price, "")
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
		handler.OutputErr("Cannot unmarshal symbolsResponse body", task.Email, err, op)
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

func getOrderById(task api.RequestData, orderId string) (api.Order, error) {
	const op = "tradeTokens.getOrderById"
	body, err := api.GetOrders(task, "", orderId, "")
	if err != nil {
		handler.OutputErr("Cannot get orders", task.Email, err, op)
		return api.Order{}, err
	}

	var ordersResponse api.OrdersResponse
	err = json.Unmarshal(body, &ordersResponse)
	if err != nil {
		handler.OutputErr("", task.Email, err, op)
		return api.Order{}, err
	}
	err = ordersResponse.CheckSuccess()
	if err != nil {
		handler.OutputErr("", task.Email, err, op)
		return api.Order{}, err
	}

	if len(ordersResponse.Orders) > 0 {
		return ordersResponse.Orders[0], nil
	}

	err = errors.New("not find order info")
	handler.OutputErr("", task.Email, err, op)
	return api.Order{}, err
}

func cancelOrder(task api.RequestData, orderId string) (bool, error) {
	const op = "tradeTokens.cancelOrder"
	body, err := api.CancelOrder(task, orderId)
	if err != nil {
		handler.OutputErr("Cannot cancel order", task.Email, err, op)
		return true, err
	}

	var cancelOrderResponse api.CancelOrderResponse
	err = json.Unmarshal(body, &cancelOrderResponse)
	if err != nil {
		handler.OutputErr("", task.Email, err, op)
		return false, err
	}

	err = cancelOrderResponse.CheckSuccess()
	if err != nil {
		handler.OutputErr("", task.Email, err, op)
		return false, err
	}

	return true, nil

}
