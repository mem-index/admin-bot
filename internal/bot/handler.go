package bot

import (
	"context"
	"log"
	"strings"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

const (
	FindMemeText = "Най\u200Bти мем"
	GetHelpText  = "Ин\u200Bфо"
)

func (b *Bot) callbackHandler(ctx context.Context, bt *bot.Bot, update *models.Update) {
	// answering callback query first to let Telegram know that we received the callback query,
	// and we're handling it. Otherwise, Telegram might retry sending the update repetitively
	// as it thinks the callback query doesn't reach to our application. learn more by
	// reading the footnote of the https://core.telegram.org/bots/api#callbackquery type.
	bt.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
		CallbackQueryID: update.CallbackQuery.ID,
		ShowAlert:       false,
	})
	bt.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: update.CallbackQuery.Message.Message.Chat.ID,
		Text:   "You selected the button: " + update.CallbackQuery.Data,
	})
}

func (b *Bot) defaultHandler(ctx context.Context, bt *bot.Bot, update *models.Update) {
	if update.Message == nil {
		return
	}

	msg := update.Message
	text := msg.Text
	chatId := msg.Chat.ID
	if strings.HasPrefix(text, "/") {
		b.greet(ctx, bt, update)
		return
	}

	if text == b.passwd {
		bt.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: chatId,
			Text:   `Вы приняты в тайное общество`,
		})
		if err := b.db.AddAdmin(ctx, chatId, msg.From.Username); err != nil {
			log.Println("add admin error", err, chatId)
		}

		return
	}
}

func (b *Bot) greet(ctx context.Context, bt *bot.Bot, update *models.Update) {
	bt.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: update.Message.Chat.ID,
		Text:   `Привет! Это бот чтобы искать мемы по ключевым словам! Напиши свой запрос и бот найдет для тебя лучший результат!`,
	})
}
