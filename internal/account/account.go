package account

import (
	"BybitSoft/internal/lib/logger/sl"
	"bufio"
	"log/slog"
	"os"
	"strings"
)

type Account struct {
	Name      string
	Email     string
	Proxy     string
	Api       string
	ApiSecret string
	ToAddress string
}

// name;email;proxy;api;api_secret;to_address

func InitAccounts(log *slog.Logger) *[]Account {
	const op = "account.InitAccounts"

	log = log.With(slog.String("op", op))

	f, err := os.Open("accounts.txt")
	if err != nil {
		log.Error("can't open the file to init accounts", sl.Err(err))
		panic(1)
	}
	defer func(f *os.File) {
		err := f.Close()
		if err != nil {
			log.Error("can't close the file", sl.Err(err))
		}
	}(f)
	var accounts []Account

	scanner := bufio.NewScanner(f)

	for scanner.Scan() {
		line := scanner.Text()
		accountData := strings.Split(line, ";")
		var account Account
		account.Name = accountData[0]
		account.Email = accountData[1]

		proxyLine := strings.Split(accountData[2], ":")
		proxy := proxyLine[2] + ":" + proxyLine[3] + "@" + proxyLine[0] + proxyLine[1]

		account.Proxy = proxy

		account.Api = accountData[3]
		account.ApiSecret = accountData[4]
		account.ToAddress = accountData[5]

		accounts = append(accounts, account)
	}

	if err := scanner.Err(); err != nil {
		log.Error("read error", sl.Err(err))
		panic(1)
	}

	return &accounts
}
