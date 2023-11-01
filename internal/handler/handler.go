package handler

import (
	"github.com/gookit/slog"
)

func HandleWithEmail(err, email string) string {
	message := err + " Email: " + email
	return message
}

func OutputErr(message string, email string, err error) {
	if message == "" {
		message = "Unknown error, read more in DEBUG logs"
	}

	slog.Error(HandleWithEmail(message, email), "\n")
	slog.Debug(err, "\n")
}
