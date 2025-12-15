package storage

import (
	"context"
	"quiz_bot/internal/entity"
)

type QuizStorage interface {
	AddQuestion(ctx context.Context, question *entity.AddQuestion) error
	GetRandomQuestion(ctx context.Context) (*entity.Question, error)
}
