package api

import (
	"BybitSoft/internal/account"
	"BybitSoft/internal/commonResponse"
	"BybitSoft/internal/config"
	"BybitSoft/internal/storage/sqlite"
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"github.com/gookit/slog"
	"io"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

type RequestData struct {
	Name            string
	client          *http.Client
	api             string
	apiSecret       string
	Email           string
	url             string
	recvWindow      string
	AccountType     string
	AddressWithdraw string
	Proxy           string
}

type MemberTypeResponse struct {
	commonResponse.CommonResponse `json:",inline"`
	MemberTypeResult              `json:"result"`
}

type MemberTypeResult struct {
	Members []Members `json:"accounts"`
}

type Members struct {
	AccountType []string `json:"AccountType"`
}

func NewRequestData(acc account.Account, cfg config.Config, sql *sqlite.Storage) (RequestData, error) {
	rd := RequestData{
		Name:            acc.Name,
		client:          httpClient(cfg.ProxyType + "://" + acc.Proxy),
		Proxy:           cfg.ProxyType + "://" + acc.Proxy,
		api:             acc.Api,
		apiSecret:       acc.ApiSecret,
		Email:           acc.Email,
		url:             "https://api.bybit.com",
		recvWindow:      "5000",
		AddressWithdraw: acc.ToAddress,
	}

	if cfg.CheckProxy {
		_, err := rd.CheckProxy()
		if err != nil {
			return RequestData{}, err
		}
	}

	if acc.Type == "" {
		body, err := GetAccountType(rd)
		if err != nil {
			return RequestData{}, err
		}
		var memberTypeResponse MemberTypeResponse
		err = json.Unmarshal(body, &memberTypeResponse)
		if err != nil {
			return RequestData{}, err
		}
		err = memberTypeResponse.CheckSuccess()
		if err != nil {
			return RequestData{}, err
		}
		accountType := memberTypeResponse.Members[0].AccountType
		for _, v := range accountType {
			if v == "SPOT" || v == "UNIFIED" {
				rd.AccountType = v
				_, err = sql.SaveAccount(acc.Email, v)
				if err != nil {
					slog.Debug("cannot save account to sql", err)
				}
				break
			}
		}
	} else {
		rd.AccountType = acc.Type
	}

	return rd, nil
}

func transport(proxy string) *http.Transport {
	proxyURL, err := url.Parse(proxy)
	if err != nil {
		log.Println(err)
	}

	return &http.Transport{
		Proxy: http.ProxyURL(proxyURL),
	}
}

func httpClient(proxy string) *http.Client {
	client := &http.Client{
		Transport: transport(proxy),
		Timeout:   10 * time.Second,
	}
	return client
}

func (rd RequestData) SendRequest(method, endPoint, params string) ([]byte, error) {

	now := time.Now()
	unixNano := now.UnixNano()
	timeStamp := unixNano / 1000000
	var signature string
	var err error
	var request *http.Request
	if method == "GET" {
		hmac256 := hmac.New(sha256.New, []byte(rd.apiSecret))
		hmac256.Write([]byte(strconv.FormatInt(timeStamp, 10) + rd.api + rd.recvWindow + params))
		signature = hex.EncodeToString(hmac256.Sum(nil))
		request, err = http.NewRequest("GET", rd.url+endPoint+"?"+params, nil)
	} else {
		hmac256 := hmac.New(sha256.New, []byte(rd.apiSecret))
		hmac256.Write([]byte(strconv.FormatInt(timeStamp, 10) + rd.api + rd.recvWindow + string(params[:])))
		signature = hex.EncodeToString(hmac256.Sum(nil))
		request, err = http.NewRequest("POST", rd.url+endPoint, bytes.NewBuffer([]byte(params)))
	}
	if err != nil {
		return nil, err
	}

	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-BAPI-API-KEY", rd.api)
	request.Header.Set("X-BAPI-SIGN", signature)
	request.Header.Set("X-BAPI-TIMESTAMP", strconv.FormatInt(timeStamp, 10))
	request.Header.Set("X-BAPI-SIGN-TYPE", "2")
	request.Header.Set("X-BAPI-RECV-WINDOW", rd.recvWindow)

	response, err := rd.client.Do(request)
	if err != nil {
		return nil, err
	}
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			log.Fatal("Body.Close() error...", err)
		}
	}(response.Body)
	elapsed := time.Since(now).Seconds()
	slog.Debugf("%s took %v seconds", endPoint, elapsed)
	body, _ := io.ReadAll(response.Body)
	return body, nil
}

func (rd RequestData) CheckProxy() ([]byte, error) {
	request, _ := http.NewRequest("GET", "https://ifconfig.me/all.json", nil)

	defer func() {
		if r := recover(); r != nil {
		}
	}()

	response, err := rd.client.Do(request)
	if err != nil {
		return nil, err
	}

	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			log.Fatal("Error...")
		}
	}(response.Body)

	body, _ := io.ReadAll(response.Body)
	return body, nil
}
