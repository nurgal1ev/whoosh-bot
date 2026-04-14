package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	BotToken string
	Debug    bool
}

func LoadConfig() *Config {
	err := godotenv.Load()
	if err != nil {
		log.Println("Error loading .env file")
	}

	botToken := os.Getenv("BOT_TOKEN")
	if botToken == "" {
		log.Fatal("Bot token not found")
	}

	debug, _ := strconv.ParseBool(os.Getenv("DEBUG"))

	return &Config{
		BotToken: botToken,
		Debug:    debug,
	}
}
