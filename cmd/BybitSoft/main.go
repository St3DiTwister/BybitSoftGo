package main

import (
	"BybitSoft/internal/account"
	"BybitSoft/internal/config"
	"BybitSoft/internal/lib/logger/handlers/slogpretty"
	"fmt"
	"log/slog"
	"os"
)

// []Account, waitingGroup, logger, config

func main() {
	cfg := config.MustLoad()
	log := setupPrettySlog()
	log.Info("---- prod by kr1lbo -----")
	log.Info("Config", slog.Int("Threads", cfg.Thread), slog.Int("Delay", cfg.Delay))
	accounts := account.InitAccounts(log)
	fmt.Println(accounts)

	fmt.Scanf("h")
}

func setupPrettySlog() *slog.Logger {
	opts := slogpretty.PrettyHandlerOptions{
		SlogOpts: &slog.HandlerOptions{
			Level: slog.LevelDebug,
		},
	}

	handler := opts.NewPrettyHandler(os.Stdout)

	return slog.New(handler)
}
