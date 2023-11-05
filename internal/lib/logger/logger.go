package logger

import (
	"github.com/gookit/slog"
	"github.com/gookit/slog/handler"
	"time"
)

func SetupModuleLogger(moduleName string, debug bool) {
	slog.Configure(func(logger *slog.SugaredLogger) {
		f := logger.Formatter.(*slog.TextFormatter)
		f.EnableColor = true
		f.TimeFormat = "02.01.06 15:04:05"
		myTemplate := "[{{datetime}}] [{{level}}] {{message}} {{data}} {{extra}}\n\n"
		f.SetTemplate(myTemplate)

		now := time.Now()
		logFile := "output/" + moduleName + "/" + now.Format("02.01") + "/app.log"
		h1 := handler.MustFileHandler(logFile, handler.WithLogLevels(slog.AllLevels))
		ff := slog.AsTextFormatter(h1.Formatter())
		ff.SetTemplate(myTemplate)
		ff.TimeFormat = "02.01.06 15:04:05"
		h1.SetFormatter(ff)
		logger.PushHandler(h1)
	})
	//defer slog.MustClose()
	if debug {
		slog.SetLogLevel(slog.LevelByName("DEBUG"))
	} else {
		slog.SetLogLevel(slog.LevelByName("INFO"))
	}
}
