package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"telegram-ollama-bot/bot"
	"telegram-ollama-bot/config"
	"telegram-ollama-bot/logger"
	"telegram-ollama-bot/ollama"
	"telegram-ollama-bot/storage"
)

func main() {
	// 1. Инициализация логгера
	logger.Init(slog.LevelInfo)

	// 2. Загрузка конфигурации
	cfg, err := config.Load()
	if err != nil {
		logger.Error("Ошибка загрузки конфигурации", "error", err)
		os.Exit(1)
	}

	if err := cfg.Validate(); err != nil {
		logger.Error("Критическая ошибка", "error", err)
		os.Exit(1)
	}

	logger.Info("Конфигурация загружена", "model", cfg.OllamaModel)

	// 3. Создание хранилища диалогов
	store := storage.NewConversationStore()

	// 4. Создание клиента Ollama
	ollamaClient := ollama.NewClient(cfg.OllamaHost, cfg.OllamaModel)

	// 5. Создание бота
	b, err := bot.New(cfg.TGToken, ollamaClient, store, cfg.OllamaModel)
	if err != nil {
		logger.Error("Ошибка создания бота", "error", err)
		os.Exit(1)
	}

	// 6. Обработка сигналов завершения
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// 7. Запуск бота в горутине
	go func() {
		logger.Info("Бот запущен и ожидает сообщения...")
		if err := b.Start(ctx); err != nil {
			logger.Error("Ошибка бота", "error", err)
		}
		cancel()
	}()

	// 8. Ожидание сигнала завершения
	<-sigChan
	logger.Info("Остановка...")
}
