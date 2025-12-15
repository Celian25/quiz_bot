package telegram

import (
	"context"
	"fmt"
	"log"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

func StartHandler(ctx context.Context, b *bot.Bot, update *models.Update) {
	if update.Message == nil {
		return
	}

	_, err := b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: update.Message.Chat.ID,
		Text: fmt.Sprintf("Добро пожаловать %s в бота для викторины.\n"+
			"Напишите /add для того чтобы добавить вопрос.\n"+""+
			"Напишите /quiz для начала викторины", update.Message.From.Username),
	})
	if err != nil {
		log.Printf("Error sending message: %v", err)
	}
}
