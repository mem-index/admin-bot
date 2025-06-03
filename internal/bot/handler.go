package bot

import (
	"context"
	"fmt"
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

	msg := update.Message.Text
	chatId := update.Message.Chat.ID
	if strings.HasPrefix(msg, "/") {
		b.sendHelp(ctx, chatId)
		return
	}

	switch msg {
	case GetHelpText:
		b.sendHelp(ctx, chatId)
		return
	case FindMemeText:
		b.suggestSearch(ctx, chatId)
		return
	}

	b.find(ctx, chatId, msg)
}

func (b *Bot) greet(ctx context.Context, bt *bot.Bot, update *models.Update) {
	bt.SendMessage(ctx, &bot.SendMessageParams{
		ChatID:      update.Message.Chat.ID,
		Text:        `Привет! Это бот чтобы искать мемы по ключевым словам! Напиши свой запрос и бот найдет для тебя лучший результат!`,
		ReplyMarkup: keyboard,
	})
}

func (b Bot) sendHelp(ctx context.Context, to int64) {
	b.bot.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: to,
		Text: `Это бот для поиска мемов по описанию. В нашей базе проиндексировано несколько сообществ специализирущюхся на описании мемов. Поиск ведется по клчевым словам, которые вы должны написать боту. Если искомый мем не попал в выборку, попробуйте изменить комбинацию слов. 

		По любым вопросам пишите @clickname.`,
		ReplyMarkup: keyboard,
	})
}

func (b Bot) suggestSearch(ctx context.Context, to int64) {
	if b.bot == nil {
		log.Println("wtf")
		return
	}
	b.bot.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: to,
		Text:   `Просто напишите ключевые слова через пробел, бот найдет для вас лучшие результаты!`,
	})
}

func (b *Bot) find(ctx context.Context, to int64, query string) {
	msg := strings.ToLower(query)
	posts, err := b.db.GetPostsByTags(ctx, msg)
	if err != nil {
		log.Println("error get posts", err)
		return
	}
	if len(posts) == 0 {
		b.notFound(ctx, to)
		return
	}
	buf := new(strings.Builder)
	for i, post := range posts {
		fmt.Fprintf(buf, "%d: %s\n", i+1, post.Link)
	}
	answer := buf.String()
	b.bot.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: to,
		Text:   answer,
	})
}

func (b *Bot) notFound(ctx context.Context, to int64) {
	b.bot.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: to,
		Text:   `Ничего не найдено по твоему запросу( Проверь его на опечатки. Слова должны быть разделены пробелом!`,
	})
}
