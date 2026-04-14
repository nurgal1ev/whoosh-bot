package main

import (
	"log"

	"github.com/nurgal1ev/whoosh-bot/internal/bot"
	"github.com/nurgal1ev/whoosh-bot/internal/config"
)

func main() {
	cfg := config.LoadConfig()

	bot, err := bot.New(cfg)
	if err != nil {
		log.Fatal(err)
	}

	bot.Start()
}
