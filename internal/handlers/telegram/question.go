package telegram

import (
	"context"
	"log"
	"quiz_bot/internal/entity"
	"quiz_bot/internal/storage"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/go-telegram/ui/keyboard/inline"
)

func QuizHandler(qs storage.QuizStorage) bot.HandlerFunc {
	return func(ctx context.Context, b *bot.Bot, update *models.Update) {
		sendRandomQuestion(ctx, b, update.Message.Chat.ID, qs)
	}
}

func AnswerHandler(q entity.Question, qs storage.QuizStorage) inline.OnSelect {
	return func(ctx context.Context, b *bot.Bot, mes models.MaybeInaccessibleMessage, data []byte) {
		question, ok := quizState[mes.Message.Chat.ID]
		if !ok {
			question = &q
		}
		_, err := b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: mes.Message.Chat.ID,
			Text:   question.Answer,
		})
		if err != nil {
			log.Println(err)
		}
		sendRandomQuestion(ctx, b, mes.Message.Chat.ID, qs)
	}
}
