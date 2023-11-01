package logger

import (
	"github.com/gookit/slog"
	"github.com/gookit/slog/handler"
	"time"
)

func SetupModuleLogger(moduleName string) {
	slog.Configure(func(logger *slog.SugaredLogger) {
		f := logger.Formatter.(*slog.TextFormatter)
		f.EnableColor = true
		f.TimeFormat = "02.01.06 15:04:05"
		myTemplate := "[{{datetime}}] [{{level}}] {{message}} {{data}} {{extra}}\n"
		f.SetTemplate(myTemplate)
	})
	//defer slog.MustClose()
	now := time.Now()
	logFile := "output/" + moduleName + "/" + now.Format("02.01") + "/app.log"
	h1 := handler.MustFileHandler(logFile, handler.WithLogLevels(slog.AllLevels))
	slog.PushHandler(h1)
	slog.SetLogLevel(slog.LevelByName("DEBUG"))
}
