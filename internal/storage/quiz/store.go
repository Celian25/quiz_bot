package quiz

import (
	"context"
	"fmt"
	"quiz_bot/internal/entity"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type MongoQuizStore struct {
	*mongo.Database
}

func (q *MongoQuizStore) AddQuestion(ctx context.Context, question *entity.AddQuestion) error {
	coll := q.Database.Collection("quiz")

	addQuestionStruct := Question{
		UserID:   int(question.UserID),
		UserName: question.From,
		Text:     question.Text,
		Answer:   question.Answer,
	}

	_, err := coll.InsertOne(ctx, addQuestionStruct)
	if err != nil {
		return fmt.Errorf("error add question: %w", err)
	}
	return nil
}

func (q *MongoQuizStore) GetRandomQuestion(ctx context.Context) (*entity.Question, error) {
	coll := q.Database.Collection("quiz")

	pipeline := mongo.Pipeline{
		{{Key: "$sample", Value: bson.D{{Key: "size", Value: 1}}}},
	}

	cur, err := coll.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, fmt.Errorf("error fetching random question: %w", err)
	}

	question := &entity.Question{}
	for cur.Next(ctx) {
		if err := cur.Decode(question); err != nil {
			return nil, fmt.Errorf("error fetching random question: %w", err)
		}
	}

	return question, nil
}

func NewMongoQuizStore(db *mongo.Database) *MongoQuizStore {
	return &MongoQuizStore{db}
}
