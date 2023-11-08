package handler

import (
	"fmt"
	"github.com/gookit/slog"
)

func HandleWithEmail(err, email string) string {
	message := err + " Email: " + email
	return message
}

func OutputErr(message string, email string, err error, op string) {
	if message == "" {
		message = "Unknown error, read more in DEBUG logs"
	}

	slog.Error(HandleWithEmail(message, email))
	slog.Debug(fmt.Errorf("%s: %w", op, err))
}
