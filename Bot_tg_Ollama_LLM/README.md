# Telegram Ollama Bot

Telegram бот с интеграцией Ollama для общения с локальными LLM моделями.

## Структура проекта

```
telegram-ollama-bot/
├── main.go              # Точка входа приложения
├── config/
│   ├── config.go        # Загрузка и валидация конфигурации
│   └── errors.go        # Ошибки конфигурации
├── logger/
│   └── logger.go        # Глобальный логгер
├── storage/
│   └── storage.go       # Хранилище истории диалогов
├── ollama/
│   └── client.go        # Клиент для Ollama API
├── bot/
│   └── bot.go           # Логика Telegram бота
├── go.mod               # Go модуль
├── .env                 #Переменные окружения
├── README.md            # Документация
└── main.exe             # Запуск бота
```

## Зависимости между пакетами

```
main.go
  ├── config/
  ├── logger/
  ├── storage/
  ├── ollama/ ──> storage/
  └── bot/ ──> logger/, ollama/, storage/
```

## Установка

1. Клонируйте репозиторий
2. Заполните значения в `.env`
3. Установите зависимости:
   ```bash
   go mod tidy
   ```
4. Запустите бота:
   ```bash
   go run main.go
   или
   ./main.exe
   можно запустить main.exe из корневой папки 
   ```

## Команды бота

- `/start` - Запуск бота, очистка истории
- `/help` - Показать справку
- `/model` - Показать текущую модель
- `/clear` - Очистить историю диалога

## Требования

- Go 1.21+
- Telegram Bot Token (получить у @BotFather)
- Запущенный Ollama сервер
