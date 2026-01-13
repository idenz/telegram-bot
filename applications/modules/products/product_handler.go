package products

import (
	errorHandler "assterisk/applications/utils/error"
	validation "assterisk/applications/utils/validate"
	"context"
	"strings"
	"time"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Handler struct {
	service *Service
}

func NewHandler(s *Service) *Handler {
	return &Handler{service: s}
}

func RegisterHandlers(b *bot.Bot, h *Handler) {

	b.RegisterHandler(bot.HandlerTypeMessageText, "add", bot.MatchTypeCommand, h.Create)
}

func (h *Handler) Create(ctx context.Context, b *bot.Bot, u *models.Update) {
	ctx_timeout, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
    
	msg := u.Message
	text := msg.Text
	args := strings.Fields(text)

	if len(args) < 9 {
		b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: msg.Chat.ID,
			Text:   "❌ Format salah!\n\n/add <SKU> <name> <price> <brand> <category> <type> <per_type> <stock>",
		})
		return
	}

	errors := errorHandler.NewBag()

	price, err := validation.Integer("price", args[3])
	errors.Add("price", err)

	stock, err := validation.Integer("stock", args[8])
	errors.Add("stock", err)

	per_type, err := validation.Integer("per_type", args[7])
	errors.Add("per_type", err)

	itype, err := validation.Type(args[6])
	errors.Add("type", err)

	if err := errors.Err(); err != nil {
		errorHandler.Handle(ctx, b, msg, err)
		return
	}

	// Convert to object id
	body := Models{
		ID:       primitive.NewObjectID(),
		SKU:      args[1],
		Name:     args[2],
		Price:    price,
		Brand:    args[4],
		Category: args[5],
		Type:     itype,
		PerType:  per_type,
		Stock:    stock,
	}

	products := h.service.Create(ctx_timeout, &body)
	if products != nil {
		errorHandler.Handle(ctx, b, msg, products)
		return
	}

	b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: msg.Chat.ID,
		Text:   "✅ Product, tersimpan!",
	})
}
