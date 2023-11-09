package api

import (
	"encoding/json"
	"fmt"
	uuid "github.com/satori/go.uuid"
)

func GetBalanceSpot(rd RequestData, coin string) ([]byte, error) {
	params := "accountType=" + rd.accountType
	if coin != "" {
		params += "&coin=" + coin
	}
	response, err := rd.SendRequest("GET", "/v5/asset/transfer/query-account-coins-balance", params)
	if err != nil {
		return nil, err
	}
	return response, nil
}

func GetBalanceFund(rd RequestData, coin string) ([]byte, error) {
	params := "accountType=FUND"
	if coin != "" {
		params += "&coin=" + coin
	}
	response, err := rd.SendRequest("GET", "/v5/asset/transfer/query-account-coins-balance", params)
	if err != nil {
		return nil, err
	}
	return response, nil
}

// GetTickers Query for the latest price snapshot, best bid/ask price, and trading volume in the last 24 hours.
func GetTickers(rd RequestData, symbol string) ([]byte, error) {
	params := "category=spot"
	if symbol != "" {
		params += "&symbol=" + symbol
	}
	response, err := rd.SendRequest("GET", "/v5/market/tickers", params)
	if err != nil {
		return nil, err
	}
	return response, nil
}

func GetAccountType(rd RequestData) ([]byte, error) {
	response, err := rd.SendRequest("GET", "/v5/user/get-member-type", "")
	if err != nil {
		return nil, err
	}
	return response, nil
}

func PlaceOrder(rd RequestData, symbol, side, orderType string, qty, price float64) ([]byte, error) {
	type Params struct {
		Category  string `json:"category"`
		Symbol    string `json:"symbol"`
		Qty       string `json:"qty"`
		Side      string `json:"side"`
		OrderType string `json:"orderType"`
		Price     string `json:"price"`
	}
	b, _ := json.Marshal(&Params{"spot", symbol, fmt.Sprintf("%v", qty), side, orderType, fmt.Sprintf("%v", price)})
	response, err := rd.SendRequest("POST", "/v5/order/create", string(b))
	if err != nil {
		return nil, err
	}
	return response, nil
}

func GetActiveOrder(rd RequestData) ([]byte, error) {
	response, err := rd.SendRequest("GET", "/v5/order/realtime", "category=spot")
	if err != nil {
		return nil, err
	}
	return response, err
}

func CancelOrder(rd RequestData, orderId string) ([]byte, error) {
	type Params struct {
		Category string `json:"category"`
		OrderId  string `json:"orderId"`
	}
	b, _ := json.Marshal(&Params{"spot", orderId})
	response, err := rd.SendRequest("POST", "/v5/order/cancel", string(b))
	if err != nil {
		return nil, err
	}
	return response, nil
}

func GetOrders(rd RequestData, symbol, orderId, limit string) ([]byte, error) {
	params := "category=spot"
	if symbol != "" {
		params += "&symbol=" + symbol
	}
	if orderId != "" {
		params += "&orderId=" + orderId
	}
	if limit != "" {
		params += "&limit=" + limit
	}
	response, err := rd.SendRequest("GET", "/v5/order/history", params)
	if err != nil {
		return nil, err
	}
	return response, nil
}

func GetSymbols(rd RequestData) ([]byte, error) {
	response, err := rd.SendRequest("GET", "/spot/v3/public/symbols", "")
	if err != nil {
		return nil, err
	}
	return response, err
}

func InternalTransfer(rd RequestData, coin, from, to string, amount float64) ([]byte, error) {
	type Params struct {
		TransferId      string `json:"transferId"`
		Coin            string `json:"coin"`
		Amount          string `json:"amount"`
		FromAccountType string `json:"fromAccountType"`
		ToAccountType   string `json:"toAccountType"`
	}
	if from == "SPOT" {
		from = rd.accountType
	}
	if to == "SPOT" {
		to = rd.accountType
	}
	id := uuid.NewV4()
	b, _ := json.Marshal(&Params{id.String(), coin, fmt.Sprintf("%v", amount), from, to})
	response, err := rd.SendRequest("POST", "/v5/asset/transfer/inter-transfer", string(b))
	if err != nil {
		return nil, err
	}
	return response, err
}
