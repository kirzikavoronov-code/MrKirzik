package bot

import (
	"context"
	"fmt"
	"strings"
	"time"

	"telegram-ollama-bot/logger"
	"telegram-ollama-bot/ollama"
	"telegram-ollama-bot/storage"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// Bot представляет Telegram бота
type Bot struct {
	api    *tgbotapi.BotAPI
	client *ollama.Client
	store  *storage.ConversationStore
	model  string
}

// New создает новый экземпляр бота
func New(token string, client *ollama.Client, store *storage.ConversationStore, model string) (*Bot, error) {
	api, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		return nil, fmt.Errorf("ошибка инициализации бота: %w", err)
	}

	return &Bot{
		api:    api,
		client: client,
		store:  store,
		model:  model,
	}, nil
}

// Username возвращает имя пользователя бота
func (b *Bot) Username() string {
	return b.api.Self.UserName
}

// Start запускает бота и начинает обработку обновлений
func (b *Bot) Start(ctx context.Context) error {
	logger.Info("Бот авторизован", "username", b.Username())

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60
	updates := b.api.GetUpdatesChan(u)

	for {
		select {
		case <-ctx.Done():
			logger.Info("Остановка бота...")
			return nil
		case update, ok := <-updates:
			if !ok {
				return nil
			}
			if update.Message != nil {
				b.handleMessage(update.Message)
			}
		}
	}
}

// handleMessage обрабатывает входящее сообщение
func (b *Bot) handleMessage(message *tgbotapi.Message) {
	if message == nil || message.Text == "" || message.From.IsBot {
		return
	}

	logger.Info("Сообщение", "user", message.From.UserName, "text", message.Text)

	if strings.HasPrefix(message.Text, "/") {
		b.handleCommand(message)
		return
	}

	b.sendChatAction(message.Chat.ID, "typing")

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Second)
	defer cancel()

	responseText, err := b.client.Chat(ctx, b.store, message.Chat.ID, message.Text)
	if err != nil {
		logger.Error("Ошибка Ollama", "error", err)
		b.sendMessage(message.Chat.ID, "Ошибка нейросети: попробуйте позже.")
		return
	}

	b.sendMessage(message.Chat.ID, responseText)
}

// handleCommand обрабатывает команды бота
func (b *Bot) handleCommand(message *tgbotapi.Message) {
	command := strings.ToLower(strings.TrimPrefix(message.Text, "/"))
	if idx := strings.Index(command, " "); idx != -1 {
		command = command[:idx]
	}

	var response string
	switch command {
	case "start":
		b.store.ClearHistory(message.Chat.ID)
		response = fmt.Sprintf("Привет, %s!\nЯ бот на базе Ollama (%s).\nПомню контекст диалога.", message.From.FirstName, b.model)
	case "help":
		response = "Команды:\n/start - Запуск\n/help - Справка\n/model - Модель\n/clear - Очистить память"
	case "model":
		response = fmt.Sprintf("Модель: %s", b.model)
	case "clear":
		b.store.ClearHistory(message.Chat.ID)
		response = "🧹 История диалога очищена."
	default:
		return
	}

	b.sendMessage(message.Chat.ID, response)
}

// sendMessage отправляет текстовое сообщение
func (b *Bot) sendMessage(chatID int64, text string) {
	msg := tgbotapi.NewMessage(chatID, text)
	_, err := b.api.Send(msg)
	if err != nil {
		logger.Error("Ошибка отправки", "error", err)
	}
}

// sendChatAction отправляет действие чата (например, "печатает...")
func (b *Bot) sendChatAction(chatID int64, action string) {
	_, _ = b.api.Send(tgbotapi.NewChatAction(chatID, action))
}
