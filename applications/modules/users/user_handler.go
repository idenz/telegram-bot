package users

import (
	"context"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

type Handler struct {
	service *Service
}

func NewHandler(s *Service) *Handler {
	return &Handler{service: s}
}

func RegisterHandlers(b *bot.Bot, h *Handler) {

	b.RegisterHandler(bot.HandlerTypeMessageText, "/start", bot.MatchTypeExact, h.Start)
}

func (h *Handler) Start(ctx context.Context, b *bot.Bot, u *models.Update) {
	// ctx_timeout, cancel := context.WithTimeout(ctx, 5*time.Second)
	// defer cancel()

	msg := u.Message

	// Convert to object id
	// _id, _ := primitive.ObjectIDFromHex(strconv.FormatInt(msg.From.ID, 16))

	// body := Models{
	// 	ID:       _id,
	// 	Uid:      msg.From.ID,
	// 	Username: msg.From.Username,
	// 	Role:     "member",
	// }
	// h.service.Register(ctx_timeout, body)

	b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: msg.Chat.ID,
		Text:   "👋 Halo, user tersimpan!",
	})
}
