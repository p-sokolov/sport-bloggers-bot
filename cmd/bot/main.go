package main

import (
	"log"
	"os"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"	
	"github.com/joho/godotenv"
	"sport-bloggers-bot/internal/bot"
)

func main() {

	// load .env variables
	_ = godotenv.Load()
	// if err != nil {
	// 	log.Fatal("Error loading .env file")
	// }

	// getting .env variables
	token := os.Getenv("TOKEN")	
	if token == "" {
	    log.Fatal("TOKEN is not set")
	}
	botAPI, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		log.Fatal(err)
	}

	commands := []tgbotapi.BotCommand {
		{
			Command:     "start",
			Description: "Начать регистрацию",
		},
	}	
	cfg := tgbotapi.NewSetMyCommands(commands...)	
	_, err = botAPI.Request(cfg)
	if err != nil {
			log.Fatal(err)
	}

	log.Printf("Authorized as %s", botAPI.Self.UserName)

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := botAPI.GetUpdatesChan(u)
	handler := bot.NewHandler(botAPI)

	for update := range updates {

		if update.Message != nil {
			handler.HandleMessage(update.Message)
			// log.Printf("ChatID=%d", update.Message.Chat.ID)
			continue
		}

		if update.CallbackQuery != nil {
			handler.HandleCallback(update.CallbackQuery)
			continue
		}
	}
}