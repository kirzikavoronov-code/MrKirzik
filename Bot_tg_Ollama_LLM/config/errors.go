package config

import "errors"

var (
	ErrMissingToken = errors.New("TELEGRAM_BOT_TOKEN не установлен")
)
