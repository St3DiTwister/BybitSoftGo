package account

import (
	"bufio"
	"fmt"
	"github.com/gookit/slog"
	"os"
	"strings"
)

type Account struct {
	Name      string
	Email     string
	Proxy     string
	Api       string
	Type      string
	ApiSecret string
	ToAddress string
}

func InitAccounts() []Account {
	const op = "account.InitAccounts"
	f, err := os.Open("accounts.txt")
	if err != nil {
		slog.Error("can't open the file to init accounts", fmt.Errorf("%s: %w", op, err))
		panic(1)
	}
	defer func(f *os.File) {
		err := f.Close()
		if err != nil {
			slog.Error("can't close the file", fmt.Errorf("%s: %w", op, err))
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
		proxy := proxyLine[2] + ":" + proxyLine[3] + "@" + proxyLine[0] + ":" + proxyLine[1]

		account.Proxy = proxy

		account.Api = accountData[3]
		account.ApiSecret = accountData[4]
		account.ToAddress = accountData[5]

		accounts = append(accounts, account)
	}

	if err := scanner.Err(); err != nil {
		slog.Error("read error", fmt.Errorf("%s: %w", op, err))
		panic(1)
	}

	return accounts
}
