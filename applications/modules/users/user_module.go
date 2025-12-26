package users

import (
	"github.com/go-telegram/bot"
	"go.mongodb.org/mongo-driver/mongo"
)

type Init struct{}

func (m *Init) Register(b *bot.Bot, db *mongo.Database) {
	repo := NewRepository(db)
	svc := NewService(repo)
	handler := NewHandler(svc)

	RegisterHandlers(b, handler)
}
