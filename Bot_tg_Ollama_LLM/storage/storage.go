package storage

import (
	"sync"
)

// Message представляет сообщение в диалоге
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ConversationStore хранит историю диалогов
type ConversationStore struct {
	mu   sync.RWMutex
	data map[int64][]Message
}

// NewConversationStore создает новое хранилище диалогов
func NewConversationStore() *ConversationStore {
	return &ConversationStore{
		data: make(map[int64][]Message),
	}
}

// AddMessage добавляет сообщение в историю диалога
func (s *ConversationStore) AddMessage(chatID int64, role, content string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.data[chatID] = append(s.data[chatID], Message{Role: role, Content: content})

	// Храним только последние 10 сообщений
	if len(s.data[chatID]) > 10 {
		s.data[chatID] = s.data[chatID][1:]
	}
}

// GetHistory возвращает историю диалога для чата
func (s *ConversationStore) GetHistory(chatID int64) []Message {
	s.mu.RLock()
	defer s.mu.RUnlock()

	history := s.data[chatID]
	result := make([]Message, len(history))
	copy(result, history)
	return result
}

// ClearHistory очищает историю диалога для чата
func (s *ConversationStore) ClearHistory(chatID int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.data, chatID)
}
