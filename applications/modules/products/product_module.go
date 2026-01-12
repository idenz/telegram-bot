package products

import (
	"context"

	"github.com/go-telegram/bot"
	"go.mongodb.org/mongo-driver/mongo"
)

type Init struct{}

func (m *Init) Register(ctx context.Context, b *bot.Bot, db *mongo.Database) {

	repo := NewRepository(db)
	svc := NewService(repo)
	handler := NewHandler(svc)

	RegisterHandlers(b, handler)
}
