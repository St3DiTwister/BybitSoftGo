package api

import (
	"BybitSoft/internal/commonResponse"
	"encoding/json"
	"strconv"
)

// BalanceResponse GetBalance REQUEST
type BalanceResponse struct {
	commonResponse.CommonResponse `json:",inline"`
	CoinsBalance                  BalanceResult `json:"result"`
}

type BalanceResult struct {
	Coins []CoinBalance `json:"balance"`
}

type CoinBalance struct {
	Coin            string  `json:"coin"`
	TransferBalance float64 `json:"transferBalance,string"`
	WalletBalance   float64 `json:"walletBalance,string"`
	Bonus           string  `json:"bonus"`
}

// TickerResponse GetTickers REQUEST
type TickerResponse struct {
	commonResponse.CommonResponse `json:",inline"`
	TickerResult                  `json:"result"`
}

type TickerResult struct {
	Tickers []CoinTicker `json:"list"`
}

type CoinTicker struct {
	Symbol     string  `json:"symbol"`
	LastPrice  float64 `json:"lastPrice,string"`
	IndexPrice string  `json:"indexPrice"`
	MarkPrice  string  `json:"markPrice"`
	Ask1Size   float64 `json:"ask1Size,string"`
	Bid1Price  float64 `json:"bid1Price,string"`
	Ask1Price  float64 `json:"ask1Price,string"`
	Bid1Size   float64 `json:"bid1Size,string"`
	Basis      string  `json:"basis"`
}

type CoinTickerRaw struct {
	Symbol     string          `json:"symbol"`
	LastPrice  json.RawMessage `json:"lastPrice"`
	IndexPrice string          `json:"indexPrice"`
	MarkPrice  string          `json:"markPrice"`
	Ask1Size   json.RawMessage `json:"ask1Size"`
	Bid1Price  json.RawMessage `json:"bid1Price"`
	Ask1Price  json.RawMessage `json:"ask1Price"`
	Bid1Size   json.RawMessage `json:"bid1Size"`
	Basis      string          `json:"basis"`
}

type TickerResponseRaw struct {
	commonResponse.CommonResponse `json:",inline"`
	TickerResult                  struct {
		Tickers []CoinTickerRaw `json:"list"`
	} `json:"result"`
}

// ToCoinTicker Функция для конвертации вспомогательной структуры в основную
func (r *CoinTickerRaw) ToCoinTicker() CoinTicker {
	var ticker CoinTicker

	// Функция для преобразования json.RawMessage в float64
	parseFloat := func(raw json.RawMessage) float64 {
		var val float64
		if err := json.Unmarshal(raw, &val); err != nil {
			// Если не удалось декодировать в float64, пробуем декодировать как строку
			var str string
			if err := json.Unmarshal(raw, &str); err == nil && str != "" {
				if floatValue, err := strconv.ParseFloat(str, 64); err == nil {
					return floatValue
				}
			}
			return 0
		}
		return val
	}

	ticker.LastPrice = parseFloat(r.LastPrice)
	ticker.Ask1Size = parseFloat(r.Ask1Size)
	ticker.Bid1Price = parseFloat(r.Bid1Price)
	ticker.Ask1Price = parseFloat(r.Ask1Price)
	ticker.Bid1Size = parseFloat(r.Bid1Size)

	ticker.Symbol = r.Symbol
	ticker.IndexPrice = r.IndexPrice
	ticker.MarkPrice = r.MarkPrice
	ticker.Basis = r.Basis

	return ticker
}

// PlaceOrderResponse PlaceOrder REQUEST
type PlaceOrderResponse struct {
	commonResponse.CommonResponse `json:",inline"`
	PlaceOrderResult              `json:"result"`
}

type PlaceOrderResult struct {
	OrderId     string `json:"orderId"`
	OrderLinkId string `json:"orderLinkId"`
}

// ActiveOrderResponse GetActiveOrder REQUEST
type ActiveOrderResponse struct {
	commonResponse.CommonResponse `json:",inline"`
	ActiveOrderResult             `json:"result"`
}

type ActiveOrderResult struct {
	ActiveOrders []ActiveOrder `json:"list"`
}

type ActiveOrder struct {
	OrderId       string  `json:"orderId"`
	Symbol        string  `json:"symbol"`
	Price         float64 `json:"price,string"`
	Qty           float64 `json:"qty,string"`
	Side          string  `json:"side"`
	OrderStatus   string  `json:"orderStatus"`
	CancelType    string  `json:"cancelType"`
	RejectReason  string  `json:"rejectReason"`
	AvgPrice      float64 `json:"avgPrice,string"`
	CumExecQty    float64 `json:"cumExecQty,string"`
	CumExecValue  float64 `json:"cumExecValue,string"`
	CumExecFee    float64 `json:"cumExecFee,string"`
	OrderType     string  `json:"orderType"`
	StopOrderType string  `json:"stopOrderType"`
	PlaceType     string  `json:"placeType"`
}

// CancelOrderResponse CancelOrder REQUEST
type CancelOrderResponse struct {
	commonResponse.CommonResponse `json:",inline"`
	CancelOrderResult             `json:"result"`
}

type CancelOrderResult struct {
	OrderId     string `json:"orderId"`
	OrderLinkId string `json:"orderLinkId"`
}

// OrdersResponse GetOrders REQUEST
type OrdersResponse struct {
	commonResponse.CommonResponse `json:",inline"`
	OrdersResult                  `json:"result"`
}

type OrdersResult struct {
	Orders []Order `json:"list"`
}

type Order struct {
	OrderId       string `json:"orderId"`
	Symbol        string `json:"symbol"`
	Price         string `json:"price"`
	Qty           string `json:"qty"`
	Side          string `json:"side"`
	OrderStatus   string `json:"orderStatus"`
	CancelType    string `json:"cancelType"`
	RejectReason  string `json:"rejectReason"`
	AvgPrice      string `json:"avgPrice"`
	CumExecQty    string `json:"cumExecQty"`
	CumExecValue  string `json:"cumExecValue"`
	CumExecFee    string `json:"cumExecFee"`
	OrderType     string `json:"orderType"`
	StopOrderType string `json:"stopOrderType"`
	PlaceType     string `json:"placeType"`
	CreatedTime   string `json:"createdTime"`
	UpdatedTime   string `json:"updatedTime"`
}

// SymbolsResponse GetSymbols REQUEST
type SymbolsResponse struct {
	commonResponse.CommonResponse `json:",inline"`
	SymbolsResult                 `json:"result"`
}

type SymbolsResult struct {
	Symbols []Symbol `json:"list"`
}

type Symbol struct {
	Name              string  `json:"name"`
	BaseCoin          string  `json:"baseCoin"`
	QuoteCoin         string  `json:"quoteCoin"`
	BasePrecision     float64 `json:"basePrecision,string"`
	QuotePrecision    float64 `json:"quotePrecision,string"`
	MinTradeQty       float64 `json:"minTradeQty,string"`
	MinPricePrecision float64 `json:"minPricePrecision,string"`
}

// InternalTransferResponse InternalTransfer REQUEST
type InternalTransferResponse struct {
	commonResponse.CommonResponse `json:",inline"`
	InternalTransferResult        `json:"result"`
}

type InternalTransferResult struct {
	TransferId string `json:"transferId"`
}

// CoinInfoResponse CoinInfo REQUEST
type CoinInfoResponse struct {
	commonResponse.CommonResponse `json:",inline"`
	CoinsInfoResult               `json:"result"`
}

type CoinsInfoResult struct {
	CoinsInfo []CoinInfoResult `json:"rows"`
}

type CoinInfoResult struct {
	Name         string           `json:"name"`
	Coin         string           `json:"coin"`
	RemainAmount string           `json:"remainAmount"`
	Chains       []CoinInfoChains `json:"chains"`
}

type CoinInfoChains struct {
	ChainType             string `json:"chainType"`
	Confirmation          string `json:"confirmation"`
	WithdrawFee           string `json:"withdrawFee"`
	DepositMin            string `json:"depositMin"`
	WithdrawMin           string `json:"withdrawMin"`
	Chain                 string `json:"chain"`
	ChainDeposit          string `json:"chainDeposit"`
	ChainWithdraw         string `json:"chainWithdraw"`
	MinAccuracy           string `json:"minAccuracy"`
	WithdrawPercentageFee string `json:"withdrawPercentageFee"`
}

// WithdrawTokenResponse WithdrawTokens REQUEST
type WithdrawTokenResponse struct {
	commonResponse.CommonResponse `json:",inline"`
	WithdrawTokenResult           `json:"result"`
}

type WithdrawTokenResult struct {
	Id string `json:"id"`
}
