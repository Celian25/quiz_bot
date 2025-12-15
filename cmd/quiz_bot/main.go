package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"quiz_bot/internal/bot"
	"quiz_bot/internal/storage/quiz"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// Send any text message to the bot after the bot has been started

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	mongoURL := os.Getenv("MONGO_URI")
	if mongoURL == "" {
		mongoURL = "mongodb://localhost:27017"
	}

	botToken := os.Getenv("BOT_TOKEN")
	if botToken == "" {
		log.Fatalln("Bot token not found")
	}

	client, err := mongo.Connect(options.Client().ApplyURI(mongoURL))
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		if err := client.Disconnect(ctx); err != nil {
			log.Fatal(err)
		}
	}()

	log.Println("Connected to MongoDB")

	db := client.Database("quiz")

	mongoStore := quiz.NewMongoQuizStore(db)
	if err = bot.StartBot(botToken, ctx, mongoStore); err != nil {
		log.Fatal(err)
	}

}
