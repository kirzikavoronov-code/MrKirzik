package ollama

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"telegram-ollama-bot/storage"
)

// Client представляет клиент для работы с Ollama API
type Client struct {
	host       string
	model      string
	httpClient *http.Client
}

// chatRequest структура запроса к Ollama API
type chatRequest struct {
	Model    string            `json:"model"`
	Messages []storage.Message `json:"messages"`
	Stream   bool              `json:"stream"`
}

// chatResponse структура ответа от Ollama API
type chatResponse struct {
	Message storage.Message `json:"message"`
	Error   string          `json:"error,omitempty"`
}

// NewClient создает новый клиент Ollama
func NewClient(host, model string) *Client {
	return &Client{
		host:  host,
		model: model,
		httpClient: &http.Client{
			Timeout: 60 * time.Second,
		},
	}
}

// Chat отправляет запрос к Ollama и возвращает ответ
func (c *Client) Chat(ctx context.Context, store *storage.ConversationStore, chatID int64, userMessage string) (string, error) {
	// Добавляем сообщение пользователя в историю
	store.AddMessage(chatID, "user", userMessage)

	// Формируем запрос с системным сообщением и историей
	messages := append([]storage.Message{{Role: "system", Content: "Ты полезный ассистент."}}, store.GetHistory(chatID)...)

	reqBody := chatRequest{
		Model:    c.model,
		Messages: messages,
		Stream:   false,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("ошибка JSON: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", c.host+"/api/chat", strings.NewReader(string(jsonData)))
	if err != nil {
		return "", fmt.Errorf("ошибка запроса: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("HTTP ошибка: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("Ollama статус: %d", resp.StatusCode)
	}

	var ollamaResp chatResponse
	if err := json.NewDecoder(resp.Body).Decode(&ollamaResp); err != nil {
		return "", fmt.Errorf("ошибка ответа: %w", err)
	}

	if ollamaResp.Error != "" {
		return "", fmt.Errorf("ошибка модели: %s", ollamaResp.Error)
	}

	// Добавляем ответ ассистента в историю
	store.AddMessage(chatID, "assistant", ollamaResp.Message.Content)

	return ollamaResp.Message.Content, nil
}
