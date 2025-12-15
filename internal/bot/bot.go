package bot

import (
	"context"
	"fmt"
	"log"
	"quiz_bot/internal/handlers/telegram"
	"quiz_bot/internal/storage"

	"github.com/go-telegram/bot"
)

func StartBot(token string, ctx context.Context, qs storage.QuizStorage) error {
	opts := []bot.Option{
		bot.WithDefaultHandler(telegram.StartHandler),
	}

	b, err := bot.New(token, opts...)
	if err != nil {
		return fmt.Errorf("error starting bot: %w", err)
	}

	b = registerHandlers(b, qs)

	log.Println("bot started")
	b.Start(ctx)

	return nil
}

func registerHandlers(b *bot.Bot, qs storage.QuizStorage) *bot.Bot {
	b.RegisterHandler(bot.HandlerTypeMessageText, "/start", bot.MatchTypeExact, telegram.StartHandler)
	b.RegisterHandler(bot.HandlerTypeMessageText, "/quiz", bot.MatchTypeExact, telegram.QuizHandler(qs))
	b.RegisterHandler(bot.HandlerTypeMessageText, "/add", bot.MatchTypeExact, telegram.AddQuestionHandler())
	b.RegisterHandler(bot.HandlerTypeMessageText, "", bot.MatchTypePrefix, telegram.AddQuestionTextHandler(qs))

	return b
}
