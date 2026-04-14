package bot

import (
	"log"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/nurgal1ev/whoosh-bot/internal/config"
)

type Bot struct {
	api *tgbotapi.BotAPI
}

func New(cfg *config.Config) (*Bot, error) {
	api, err := tgbotapi.NewBotAPI(cfg.BotToken)
	if err != nil {
		return nil, err
	}
	api.Debug = cfg.Debug
	return &Bot{api: api}, nil
}

func (b *Bot) Start() {
	updateConfig := tgbotapi.NewUpdate(0)
	updateConfig.Timeout = 60
	updates := b.api.GetUpdatesChan(updateConfig)

	for update := range updates {
		if update.Message == nil {
			continue
		}

		log.Printf("📩 Получено сообщение: %s", update.Message.Text)

		msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Привет")
		msg.ReplyToMessageID = update.Message.MessageID
		if _, err := b.api.Send(msg); err != nil {
			panic(err)
		}
	}
}
