package main

import (
	"context"
	"index-bot/internal/bot"
	"index-bot/internal/config"
	"index-bot/internal/repository"
	"log"
	"os"
	"os/signal"

	"github.com/joho/godotenv"
)

// Send any text message to the bot after the bot has been started

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("load env file error", err.Error())
	}
	var cfg config.Config
	if err := cfg.Env(); err != nil {
		panic(err)
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	conn := cfg.DSN()
	db, err := repository.NewDatabase(ctx, conn)
	if err != nil {
		panic(err)
	}
	controller, err := bot.New(cfg.BotToken, *db)
	if err != nil {
		panic(err)
	}
	log.Println("Start polling")
	controller.Poll(ctx)
	log.Println("Stop polling")
}
