package tradeVolume

import (
	"BybitSoft/internal/api"
	"BybitSoft/internal/config"
	"BybitSoft/internal/handler"
	"BybitSoft/internal/lib/logger"
	"BybitSoft/internal/tradeVolume/ws"
	"BybitSoft/internal/utils"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/gookit/slog"
	"strings"
	"time"
)

const moduleName = "TradeVolume"

func StarterTradeVolume(tasks *[]api.RequestData, cfg *config.Config) {

	count := 0
	logger.SetupModuleLogger(moduleName, cfg.Debug)
	tasksCount := len(*tasks)

	slog.Info("App is running")
	slog.Info("Total account:", tasksCount)
	slog.Info("Task:\t", moduleName)
	utils.LogCfg(*cfg)

	successesCount := 0
	var balanceChanges float64

	for _, task := range *tasks {

		startTradeTokens(task, *cfg, &successesCount, &balanceChanges)
		count += 1

		if cfg.Delay != 0 && successesCount != tasksCount-1 {
			sleep := utils.GetTimeSleep(*cfg)
			slog.Info("Sleep: ", sleep.Seconds(), "seconds")
			time.Sleep(sleep)

		}
	}
	slog.Info("Success:", successesCount, "/", tasksCount)
	balanceChanges, _ = utils.TruncFloat(balanceChanges, 6)
	slog.Printf("Total balance changes on %v accounts: %v %s", tasksCount, balanceChanges, strings.Split(cfg.Volume.CoinPair, "-")[1])
}

func startTradeTokens(task api.RequestData, cfg config.Config, success *int, balanceChanges *float64) {
	const op = "tradeVolume.startTradeTokens"

	coinStable := strings.Split(cfg.Volume.CoinPair, "-")
	coin := coinStable[0]
	stable := coinStable[1]
	symbol := coin + stable

	volumeTarget := cfg.Volume.TotalVolume
	if cfg.Volume.VolumeDeviation != 0 {
		var volumeDeviation float64
		volumeDeviation = utils.RandFloat(0, cfg.Volume.VolumeDeviation)
		volumeTarget -= volumeDeviation
	}

	symbolInfo, err := getSymbols(task, symbol)
	if err != nil {
		return
	}

	qtyPrecision := utils.GetPrecision(symbolInfo.BasePrecision)
	pricePrecision := utils.GetPrecision(symbolInfo.MinPricePrecision)

	orderBook := make(chan ws.OrderBook)

	wsCfg := &ws.Configuration{
		Addr:           ws.HostReal,
		Proxy:          task.Proxy,
		AutoReconnect:  true,
		DebugMode:      false,
		LocalOrderBook: &orderBook,
	}
	b := ws.New(wsCfg)
	b.Subscribe(ws.OrderBookL1 + "." + coin + stable)
	b.On(ws.OrderBookL1, handleOrderBook)
	b.Start()

	var volume float64

	coinBalance, stableBalance, err := getCoinsBalance(task, stable, coin)
	if err != nil {
		return
	}
	startStableBalance := stableBalance

	var volumeIdentifier string
	if cfg.Volume.VolumeIdentifier == "STABLE" {
		volumeIdentifier = stable
	} else {
		volumeIdentifier = coin
	}

	slog.Printf("%s account is up and running. Email: %s\n\t\t\t   Balances: %v %s | %v %s\n\t\t\t   Volume target: %v %s",
		task.Name, task.Email, utils.CastToString(coinBalance), coin, stableBalance, stable, volumeTarget, volumeIdentifier)

	var volumeCoin, volumeStable float64
	var firstTradeComplete bool
	for {
		msg := <-orderBook
		if coinBalance > symbolInfo.MinTradeQty {
			qty, _ := utils.TruncFloat(coinBalance, qtyPrecision)
			sellPrice := msg.Bids[0].Price * cfg.Volume.ReductionMultiplier
			sellPrice, _ = utils.TruncFloat(sellPrice, pricePrecision)

			_, err := placeOrder(task, qty, sellPrice, symbol, "Sell", "IOC")
			if err != nil {
				return
			}
		}
		spread := (msg.Asks[0].Price - msg.Bids[0].Price) / msg.Asks[0].Price
		if spread > cfg.Volume.MinSpread {
			continue
		}

		size := getSize(msg, volume, volumeTarget, stableBalance, cfg.Volume.VolumeIdentifier)
		if size == 0 {
			break
		}

		if size < symbolInfo.MinTradeQty {
			size = symbolInfo.MinTradeQty * 2
		}

		if size*msg.Asks[0].Price < cfg.Volume.MinBuyVolume {
			if cfg.Volume.VolumeIdentifier == "STABLE" && volumeTarget-volume > (cfg.Volume.MinBuyVolume*2) {
				continue
			}
			if cfg.Volume.VolumeIdentifier == "COIN" && ((volumeTarget-volume)*msg.Asks[0].Price) > (cfg.Volume.MinBuyVolume*2) {
				continue
			}
		}

		if !firstTradeComplete && size*msg.Asks[0].Price < cfg.Volume.FirstTrade && stableBalance/2 > cfg.Volume.FirstTrade {
			if cfg.Volume.VolumeIdentifier == "STABLE" {
				if volumeTarget/2 > cfg.Volume.FirstTrade {
					continue
				}
			} else {
				if (volumeTarget/2)*msg.Asks[0].Price > cfg.Volume.FirstTrade {
					continue
				}
			}
		}
		size, _ = utils.TruncFloat(size, qtyPrecision)
		orderIdBuy, err := placeOrder(task, size, msg.Asks[0].Price, symbol, "Buy", "FOK")
		if err != nil {
			return
		}

		orderBuy, err := getOrderById(task, orderIdBuy)
		if err != nil {
			return
		}

		if orderBuy.OrderStatus == "Cancelled" {
			continue
		}

		if !firstTradeComplete {
			firstTradeComplete = true
		}

		sellPrice := msg.Bids[0].Price * cfg.Volume.ReductionMultiplier
		sellPrice, _ = utils.TruncFloat(sellPrice, pricePrecision)
		if orderBuy.CumExecFee == "" {
			size -= size / 100
		} else {
			size -= utils.CastToFloat64(orderBuy.CumExecFee)
		}
		size, _ = utils.TruncFloat(size, qtyPrecision)

		orderIdSell, err := placeOrder(task, size, sellPrice, symbol, "Sell", "IOC")
		if err != nil {
			return
		}

		coinBalance, stableBalance, err = getCoinsBalance(task, stable, coin)
		if err != nil {
			return
		}

		orderSell, err := getOrderById(task, orderIdSell)
		if err != nil {
			return
		}

		slog.Printf("Bought %v %s by %v %s \n\t\t\t   Sell %v %s by %v %s",
			orderBuy.CumExecQty, coin, orderBuy.AvgPrice, stable, orderSell.CumExecQty, coin, orderSell.AvgPrice, stable)

		volumeCoin += utils.CastToFloat64(orderBuy.CumExecQty) + utils.CastToFloat64(orderSell.CumExecQty)
		volumeStable += (utils.CastToFloat64(orderBuy.CumExecQty) * utils.CastToFloat64(orderBuy.AvgPrice)) + (utils.CastToFloat64(orderSell.CumExecQty) * utils.CastToFloat64(orderSell.AvgPrice))
		if cfg.Volume.VolumeIdentifier == "STABLE" {
			volume += (utils.CastToFloat64(orderBuy.CumExecQty) * utils.CastToFloat64(orderBuy.AvgPrice)) + (utils.CastToFloat64(orderSell.CumExecQty) * utils.CastToFloat64(orderSell.AvgPrice))
		} else {
			volume += utils.CastToFloat64(orderBuy.CumExecQty) + utils.CastToFloat64(orderSell.CumExecQty)
		}

		if volume >= volumeTarget && coinBalance < symbolInfo.MinTradeQty {
			break
		}
	}

	b.Off(ws.OrderBookL1, handleOrderBook)
	b.Close()

	coinBalance, stableBalance, err = getCoinsBalance(task, stable, coin)
	if err != nil {
		return
	}

	*success += 1
	*balanceChanges += stableBalance - startStableBalance

	var message string
	message = fmt.Sprintf("Total volume: %v %s | %v %s \n\t\t\t   Balances: %v %s | %v %s\n\t\t\t   Balance changes: %v %s",
		volumeCoin, coin, volumeStable, stable, utils.CastToString(coinBalance), coin, stableBalance, stable, stableBalance-startStableBalance, stable)
	slog.Info("Success!", message, "Email:", task.Email)
}

func handleOrderBook(symbol string, data ws.OrderBook, localOrderBook *chan ws.OrderBook) {
	//log.Printf("handleOrderBook %v/%v", symbol, data)
	select {
	case *localOrderBook <- data:
		//
	default:
		//
	}
}

func getOrderById(task api.RequestData, orderId string) (api.Order, error) {
	const op = "tradeVolume.getOrderById"
	for {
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
	}
	//
	//err = errors.New("not find order info")
	//handler.OutputErr("", task.Email, err, op)
	//return api.Order{}, err
}

func getSize(msg ws.OrderBook, volume, volumeTarget, stableBalance float64, volumeIdentifier string) float64 {
	var size float64

	if volume-volumeTarget >= 0 {
		return 0
	}

	if msg.Asks[0].Amount > msg.Bids[0].Amount {
		size = msg.Bids[0].Amount
	} else {
		size = msg.Asks[0].Amount
	}
	if volumeIdentifier == "STABLE" {
		if size*2*msg.Asks[0].Price > volumeTarget-volume {
			size = ((volumeTarget - volume) / 2) / msg.Asks[0].Price
		}
	} else {
		if size*2 > volumeTarget-volume {
			size = (volumeTarget - volume) / 2
		}
	}

	if size*msg.Asks[0].Price > stableBalance {
		size = stableBalance * 0.99 / msg.Asks[0].Price
	}

	return size
}

func getCoinsBalance(task api.RequestData, stable, coin string) (float64, float64, error) {
	const op = "tradeVolume.getCoinsBalance"
	body, err := api.GetBalance(task, "SPOT", stable+","+coin)
	if err != nil {
		handler.OutputErr("Cannot get balance", task.Email, err, op)
		return 0, 0, err
	}
	var balanceResponse api.BalanceResponse
	err = json.Unmarshal(body, &balanceResponse)
	if err != nil {
		handler.OutputErr("Cannot unmarshal balanceResponse body", task.Email, err, op)
		return 0, 0, err
	}

	err = balanceResponse.CheckSuccess()
	if err != nil {
		handler.OutputErr("", task.Email, err, op)
		return 0, 0, err
	}

	var coinBalance, stableBalance float64
	for _, v := range balanceResponse.CoinsBalance.Coins {
		if v.Coin == coin {
			coinBalance = v.TransferBalance
		}
		if v.Coin == stable {
			stableBalance = v.TransferBalance
		}
	}

	return coinBalance, stableBalance, nil
}

func getSymbols(task api.RequestData, symbolName string) (api.Symbol, error) {
	const op = "tradeVolume.getSymbols"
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

func placeOrder(task api.RequestData, qty, price float64, symbol, side, timeInForce string) (string, error) {
	const op = "tradeVolume.placeOrder"
	body, err := api.PlaceOrder(task, symbol, side, "Limit", qty, price, timeInForce)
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
