package bot

import (
	"context"
	"log"
	"regexp"
	"strings"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/google/uuid"
)

const (
	FindMemeText = "Най\u200Bти мем"
	GetHelpText  = "Ин\u200Bфо"
)

func (b *Bot) menuHandler(ctx context.Context, bt *bot.Bot, update *models.Update) {
	if update.CallbackQuery == nil {
		return
	}
	data := update.CallbackQuery.Data
	bt.AnswerCallbackQuery(ctx, &bot.AnswerCallbackQueryParams{
		CallbackQueryID: update.CallbackQuery.ID,
		ShowAlert:       false,
	})
	m, err := b.db.MemeForCheck(ctx)
	if err != nil {
		log.Println("get for check", err)
		return
	}

	if data != "menu_check" {
		return
	}

	resp := strings.Builder{}
	resp.WriteString("Отлично\\! вот мем на проверку: ")
	resp.WriteString("[Пост](" + EscapeMarkdown(m.Link) + ")")
	resp.WriteRune('\n')
	resp.WriteString("Теги из подписи:\n")
	resp.WriteString("`" + EscapeMarkdown(m.Caption()) + "`\n")
	resp.WriteRune('\n')
	resp.WriteString("Распознаные слова:\n")
	resp.WriteString("`" + EscapeMarkdown(m.Recognised()) + "`\n")
	resp.WriteRune('\n')
	resp.WriteString("Вынесете вердикт или напишите свое резюме\n")

	kbd := newCheckKbd(m.Id)

	_, err = bt.SendMessage(ctx, &bot.SendMessageParams{
		ChatID:      update.CallbackQuery.Message.Message.Chat.ID,
		Text:        resp.String(),
		ParseMode:   models.ParseModeMarkdown,
		ReplyMarkup: kbd,
	})
	if err != nil {
		log.Println("send msg error", err)
	}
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
			ChatID:      chatId,
			Text:        `Вы приняты в тайное общество`,
			ReplyMarkup: menuKbd,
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
		Text:   `Введите пароль`,
	})
}

var menuKbd = models.InlineKeyboardMarkup{
	InlineKeyboard: [][]models.InlineKeyboardButton{
		{
			{Text: "Список модераторов", CallbackData: "menu_moderators"},
			{Text: "Выписать инвайт", CallbackData: "menu_invite"},
		}, {
			{Text: "Проверка мемов", CallbackData: "menu_check"},
		},
	},
}

func newCheckKbd(id uuid.UUID) models.InlineKeyboardMarkup {
	return models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{
				{Text: "Одобрить", CallbackData: "check_approve_" + id.String()},
				{Text: "Отклонить", CallbackData: "check_reject_" + id.String()},
			}, {
				{Text: "Пропустить", CallbackData: "check_skip_" + id.String()},
			},
		},
	}
}

var re = regexp.MustCompile(`([\\\*\_\{\}\[\]\(\)\#\+\-\.\!\|\~\>])`)

func EscapeMarkdown(text string) string {
	// Регулярное выражение для поиска всех спец. символов Markdown
	return re.ReplaceAllString(text, `\$1`)
}
