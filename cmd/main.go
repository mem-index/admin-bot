package main

import (
	"context"
	"index-bot/internal/bot"
	"index-bot/internal/config"
	"index-bot/internal/repository"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"
)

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
	controller, err := bot.New(cfg.BotToken, *db, cfg.Passwd)
	if err != nil {
		panic(err)
	}
	log.Println("Start polling")
	go controller.Poll(ctx)

	quit := make(chan os.Signal, 1)

	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM, os.Interrupt)
	<-quit

	log.Println("Stop polling")
}
