package bot

import (
	"context"
	repository "index-bot/internal/repository"
	"time"

	"github.com/go-telegram/bot"
)

type Bot struct {
	bot    *bot.Bot
	db     repository.Database
	passwd string
}

func New(token string, db repository.Database, passwd string) (*Bot, error) {
	bt := &Bot{
		db:     db,
		passwd: passwd,
	}
	opts := []bot.Option{
		bot.WithDefaultHandler(bt.defaultHandler),
		bot.WithCallbackQueryDataHandler("button", bot.MatchTypePrefix, bt.callbackHandler),
		bot.WithCheckInitTimeout(time.Second * 20),
	}
	b, err := bot.New(token, opts...)
	if nil != err {
		return nil, err
	}

	b.RegisterHandler(bot.HandlerTypeMessageText, "start", bot.MatchTypeCommand, bt.greet)

	bt.bot = b
	return bt, nil
}

func (b Bot) Poll(ctx context.Context) {
	b.bot.Start(ctx)
}
