package bot

import (
	"log"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/nurgal1ev/whoosh-bot/internal/config"

	"github.com/nurgal1ev/whoosh-bot/internal/downloader"
	"strings"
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
	startTime := time.Now()
	log.Printf("Бот запущен в %s", startTime.Format("15:04:05"))

	updateConfig := tgbotapi.NewUpdate(0)
	updateConfig.Timeout = 60
	updates := b.api.GetUpdatesChan(updateConfig)

	for update := range updates {
		if update.Message == nil {
			continue
		}

		if update.Message.Time().Before(startTime) {
			log.Printf("⏭Пропускаю старое сообщение (отправлено в %s, бот запущен в %s)",
				update.Message.Time().Format("15:04:05"),
				startTime.Format("15:04:05"))
			continue
		}

		log.Printf("Получено сообщение: %s", update.Message.Text)

		if strings.Contains(update.Message.Text, "youtube.com/watch") ||
			strings.Contains(update.Message.Text, "youtu.be/") ||
			strings.Contains(update.Message.Text, "youtube.com/shorts/") {

			chatAction := tgbotapi.NewChatAction(update.Message.Chat.ID, tgbotapi.ChatUploadVideo)
			if _, err := b.api.Send(chatAction); err != nil {
				log.Printf("Ошибка отправки статуса: %v", err)
			}

			stream, err := downloader.DownloadVideo(update.Message.Text)
			if err != nil {
				log.Printf("Ошибка скачивания: %v", err)
				errorMsg := tgbotapi.NewMessage(update.Message.Chat.ID, "❌ Не удалось скачать видео. Проверь ссылку и попробуй снова.")
				errorMsg.ReplyToMessageID = update.Message.MessageID
				b.api.Send(errorMsg)
				continue
			}

			videoReader := tgbotapi.FileReader{Name: "video.mp4", Reader: stream}
			videoMsg := tgbotapi.NewVideo(update.Message.Chat.ID, videoReader)
			videoMsg.ReplyToMessageID = update.Message.MessageID

			if _, err := b.api.Send(videoMsg); err != nil {
				log.Printf("Ошибка отправки видео: %v", err)
				errorMsg := tgbotapi.NewMessage(update.Message.Chat.ID, "❌ Не удалось отправить видео. Возможно, файл слишком большой (Telegram ограничивает 50 МБ).")
				errorMsg.ReplyToMessageID = update.Message.MessageID
				b.api.Send(errorMsg)
			}

			stream.Close()
		} else {
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Вуууу! Я - бот для скачивания видео из YT. Отправь мне ссылку на YouTube :)")
			msg.ReplyToMessageID = update.Message.MessageID
			if _, err := b.api.Send(msg); err != nil {
				log.Printf("Ошибка отправки: %v", err)
			}
		}
	}
}
