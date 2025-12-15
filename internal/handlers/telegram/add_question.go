package telegram

import (
	"context"
	"log"
	"quiz_bot/internal/entity"
	"quiz_bot/internal/storage"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

type AddState struct {
	Step     int // 1 = ждём вопрос, 2 = ждём ответ
	Question string
}

var addState = map[int64]*AddState{}

func AddQuestionTextHandler(qs storage.QuizStorage) bot.HandlerFunc {
	return func(ctx context.Context, b *bot.Bot, update *models.Update) {

		chatID := update.Message.Chat.ID
		text := update.Message.Text

		state, ok := addState[chatID]
		if !ok {
			return
		}

		if state.Step == 1 {
			// получили вопрос
			state.Question = text
			state.Step = 2

			_, err := b.SendMessage(ctx, &bot.SendMessageParams{
				ChatID: chatID,
				Text:   "Теперь введите ответ:",
			})
			if err != nil {
				log.Println(err)
			}
			return
		}

		if state.Step == 2 {
			// получили ответ → сохраняем
			addQuestion := entity.AddQuestion{
				UserID: update.Message.From.ID,
				Question: entity.Question{
					From:   update.Message.From.Username,
					Text:   state.Question,
					Answer: text,
				},
			}

			if err := qs.AddQuestion(ctx, &addQuestion); err != nil {
				b.SendMessage(ctx, &bot.SendMessageParams{
					ChatID: chatID,
					Text:   "Ошибка при сохранении вопроса",
				})
				return
			}

			delete(addState, chatID)

			_, err := b.SendMessage(ctx, &bot.SendMessageParams{
				ChatID: chatID,
				Text:   "Вопрос успешно добавлен 🎉",
			})
			if err != nil {
				log.Println(err)
			}
		}
	}
}

func AddQuestionHandler() bot.HandlerFunc {
	return func(ctx context.Context, b *bot.Bot, update *models.Update) {

		chatID := update.Message.Chat.ID

		addState[chatID] = &AddState{
			Step: 1,
		}

		_, err := b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: chatID,
			Text:   "Введите вопрос:",
		})
		if err != nil {
			log.Println(err)
		}
	}
}
