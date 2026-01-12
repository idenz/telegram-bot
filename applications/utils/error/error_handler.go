package errorHandler

import (
	"context"
	"errors"
	"log"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

func Handle(
	ctx context.Context,
	b *bot.Bot,
	msg *models.Message,
	err error,
) {
	// DEV LOG
	log.Printf("[ERROR] %+v\n", err)

	userMsg := "❌ Terjadi kesalahan"

	var appErr *AppError
	if errors.As(err, &appErr) {
		userMsg = appErr.UserMessage
	}

	b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: msg.Chat.ID,
		Text:   userMsg,
	})
}
