package logger

import (
	"log/slog"
	"os"
)

var log *slog.Logger

// Init инициализирует глобальный логгер
func Init(level slog.Level) {
	log = slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: level,
	}))
}

// Get возвращает экземпляр логгера
func Get() *slog.Logger {
	if log == nil {
		Init(slog.LevelInfo)
	}
	return log
}

// Info логирует информационное сообщение
func Info(msg string, args ...any) {
	Get().Info(msg, args...)
}

// Error логирует ошибку
func Error(msg string, args ...any) {
	Get().Error(msg, args...)
}

// Warn логирует предупреждение
func Warn(msg string, args ...any) {
	Get().Warn(msg, args...)
}

// Debug логирует отладочное сообщение
func Debug(msg string, args ...any) {
	Get().Debug(msg, args...)
}
