package telegram

import (
	"context"
	"log"
	"quiz_bot/internal/entity"
	"quiz_bot/internal/storage"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/ui/keyboard/inline"
)

var quizState = map[int64]*entity.Question{}

func sendRandomQuestion(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	qs storage.QuizStorage,
) {
	question, err := qs.GetRandomQuestion(ctx)
	if err != nil {
		log.Printf("Error getting random question: %v", err)
		b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: chatID,
			Text:   "Не удалось получить вопрос",
		})
		return
	}

	quizState[chatID] = question

	_, err = b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: chatID,
		Text:   question.Text,
		ReplyMarkup: inline.New(b, inline.WithPrefix("quiz")).
			Row().
			Button("Ответить", nil, AnswerHandler(*question, qs)),
	})
	if err != nil {
		log.Println(err)
	}
}
