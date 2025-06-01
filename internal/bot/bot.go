package bot

import (
	"context"
	"fmt"
	repository "index-bot/internal/repository"
	"log"
	"strings"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

type Bot struct {
	bot *bot.Bot
	db  repository.Database
}

func New(token string, db repository.Database) (*Bot, error) {
	bt := Bot{
		db: db,
	}
	opts := []bot.Option{
		bot.WithDefaultHandler(bt.defaultHandler),
	}
	b, err := bot.New(token, opts...)
	if nil != err {
		return nil, err
	}

	b.RegisterHandler(bot.HandlerTypeMessageText, "find", bot.MatchTypeCommand, bt.find)

	bt.bot = b
	return &bt, nil
}

func (b Bot) defaultHandler(ctx context.Context, bt *bot.Bot, update *models.Update) {
	bt.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: update.Message.Chat.ID,
		Text:   `Напишите команду /find и через пробел слова для поиска!`,
	})
}

func (b Bot) find(ctx context.Context, bt *bot.Bot, update *models.Update) {
	msg := strings.ToLower(update.Message.Text)
	tokens := strings.Split(msg, " ")
	posts, err := b.db.GetPostsByTags(ctx, tokens)
	if err != nil {
		log.Println("error get posts", err)
		return
	}
	buf := new(strings.Builder)
	for i, post := range posts {
		fmt.Fprintf(buf, "%d: %s\n", i+1, post.Link)
	}
	answer := buf.String()
	bt.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: update.Message.Chat.ID,
		Text:   answer,
	})
}

func (b Bot) Poll(ctx context.Context) {
	b.bot.Start(ctx)
}
