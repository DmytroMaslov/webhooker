package logger

import (
	"log/slog"
	"os"
)

// var logFile *os.File
var _ = InnitLogger()

// const (
// 	defaultLogFileName = "./tmp/app.log"
// )

func InnitLogger() *slog.Logger {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))
	slog.SetDefault(logger)
	return logger
}

// func initFileLogger() {
// 	logFilePath, ok := os.LookupEnv("APP_LOG_FILE")
// 	if !ok {
// 		logFilePath = defaultLogFileName
// 	}
// 	logFile, err := os.OpenFile(logFilePath, os.O_APPEND|os.O_RDWR|os.O_CREATE, 0644)
// 	if err != nil {
// 		log.Fatalf("open log file: %s", err.Error())
// 	}
// 	logger := slog.New(slog.NewTextHandler(logFile, &slog.HandlerOptions{
// 		Level: slog.LevelDebug,
// 	}))
// 	slog.SetDefault(logger)
// }

func LoggerWithPrefix(prefix string) *slog.Logger {
	return slog.Default().With("prefix", prefix)
}

// func CloseFileLogger() error {
// 	return logFile.Close()
// }
