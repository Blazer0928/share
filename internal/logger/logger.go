package logger

import (
	"log/slog"
	"os"
)

type Logger struct {
	*slog.Logger
}

func New() *Logger {

	handler := slog.NewTextHandler(
		os.Stdout,
		&slog.HandlerOptions{
			Level:     slog.LevelInfo,
			AddSource: false,
		},
	)
	return &Logger{
		Logger: slog.New(handler),
	}
}
