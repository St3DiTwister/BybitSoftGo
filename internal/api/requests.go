package api

func GetBalanceSpot(rd RequestData) ([]byte, error) {
	response, err := rd.SendRequest("GET", "/v5/asset/transfer/query-account-coins-balance", "accountType="+rd.accountType)
	if err != nil {
		return nil, err
	}
	return response, nil
}

func GetBalanceFund(rd RequestData) ([]byte, error) {
	response, err := rd.SendRequest("GET", "/v5/asset/transfer/query-account-coins-balance", "accountType=FUND")
	if err != nil {
		return nil, err
	}
	return response, nil
}

func GetTickers(rd RequestData) ([]byte, error) {
	response, err := rd.SendRequest("GET", "/v5/market/tickers", "category=spot")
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
