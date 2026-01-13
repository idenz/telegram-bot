package products

import (
	errorHandler "assterisk/applications/utils/error"
	"assterisk/applications/utils/formater"
	"assterisk/applications/utils/helpers"
	validation "assterisk/applications/utils/validate"
	"context"
	"fmt"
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

	// Command Handlers
	b.RegisterHandler(bot.HandlerTypeMessageText, "add", bot.MatchTypeCommand, h.Create)
	b.RegisterHandler(bot.HandlerTypeMessageText, "find", bot.MatchTypeCommand, h.FindProduct)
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
			Text:   "❌ Format salah!\n\n/add <name> <price> <price_per_type> <brand> <category> <type> <qty_per_type> <stock>",
		})
		return
	}

	errors := errorHandler.NewBag()

	price, err := validation.Integer64("price", args[2])
	errors.Add("price", err)

	price_per_type, err := validation.Integer64("price_per_type", args[3])
	errors.Add("price_per_type", err)

	stock, err := validation.Integer("stock", args[8])
	errors.Add("stock", err)

	per_type, err := validation.Integer("per_type", args[7])
	errors.Add("per_type", err)

	itype, err := validation.Type(args[6])
	errors.Add("type", err)

	product_name := strings.ReplaceAll(args[1], "-", " ")
	SKU := helpers.GenerateSKU(args[5], product_name, int(time.Now().Unix()%10000))

	if err := errors.Err(); err != nil {
		errorHandler.Handle(ctx, b, msg, err)
		return
	}

	// Convert to object id
	body := Models{
		ID:           primitive.NewObjectID(),
		SKU:          SKU,
		Name:         product_name,
		Price:        price,
		PricePerType: price_per_type,
		Brand:        args[4],
		Category:     args[5],
		Type:         itype,
		QtyPerType:   per_type,
		Stock:        stock,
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

func (h *Handler) FindProduct(ctx context.Context, b *bot.Bot, u *models.Update) {
	ctx_timeout, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	msg := u.Message
	args := strings.TrimSpace(msg.Text)
	args = strings.TrimPrefix(args, "/find ")
	args = strings.TrimSpace(args)

	if args == "" {
		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: msg.Chat.ID,
			Text:   "❌ Contoh penggunaan:\n/find Kantong Plastik",
		})
		return
	}

	page := 1
	keyword := args
	limit := 5

	products, err := h.service.FindWithKeyword(ctx_timeout, keyword, page, limit)
	if err != nil || len(products) == 0 {
		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: msg.Chat.ID,
			Text:   "❌ Produk tidak ditemukan",
		})
		return
	}

	count, err := h.service.CountProducts(ctx_timeout, keyword)
	if err != nil || count == 0 {
		_, _ = b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: msg.Chat.ID,
			Text:   "❌ Produk tidak ditemukan",
		})
		return
	}

	pages := count / int64(limit)
	if count%int64(limit) != 0 {
		pages++
	}

	var builder strings.Builder
	builder.WriteString("✅ *Hasil Pencarian:*\n\n")

	for i, p := range products {

		safeName := helpers.EscapeMd(p.Name)
		safeSKU := helpers.EscapeMd(p.SKU)
		safeCategory := helpers.EscapeMd(p.Category)
		safeType := helpers.EscapeMd(p.Type)

		safeHargaBeli := helpers.EscapeMd(formater.FormatRupiah(p.HargaBeli))
		safePrice := helpers.EscapeMd(formater.FormatRupiah(p.Price))
		safePricePerType := helpers.EscapeMd(formater.FormatRupiah(p.PricePerType))

		builder.WriteString(fmt.Sprintf(
			"> *%d\\.* %s\n", i+1, safeName,
		))
		builder.WriteString(fmt.Sprintf(
			"> 🆔 SKU : %s\n", safeSKU,
		))
		builder.WriteString(fmt.Sprintf(
			"> 📂 %s\n", safeCategory,
		))
		builder.WriteString(fmt.Sprintf(
			"> 💳 Harga beli/Ikat : %s\n", safeHargaBeli,
		))
		builder.WriteString(fmt.Sprintf(
			"> 💸 Price : %s\n", safePrice,
		))
		builder.WriteString(fmt.Sprintf(
			"> 💸 Price/%s : %s\n\n", safeType, safePricePerType,
		))
	}

	keyboard := &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{},
	}

	row := []models.InlineKeyboardButton{}
	if int64(len(products)) < count {
		row = append(row, models.InlineKeyboardButton{
			Text:         "Next ➡️",
			CallbackData: fmt.Sprintf("%s|%d", keyword, page+1),
		})
	}

	keyboard.InlineKeyboard = append(keyboard.InlineKeyboard, row)

	_, err = b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID:      msg.Chat.ID,
		Text:        builder.String(),
		ParseMode:   models.ParseModeMarkdown,
		ReplyMarkup: keyboard,
	})

	if err != nil {
		fmt.Printf("Gagal mengirim pesan: %v\n", err)
	}

}
