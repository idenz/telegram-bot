package app

import (
	"assterisk/applications/config"
	"assterisk/applications/databases"
	"assterisk/applications/modules/products"
	"assterisk/applications/modules/users"
	"time"

	"context"
	"log"

	"github.com/go-telegram/bot"
	"go.mongodb.org/mongo-driver/mongo"
)

type Module interface {
	Register(context.Context, *bot.Bot, *mongo.Database)
}

func Run(ctx context.Context) {

	ctx_timeout, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Config
	cfg, err := config.Load("configs.yaml")
	if err != nil {
		log.Fatal("failed to load config:", err)
	}

	// Database
	mongoClient, err := databases.NewMongoClient(ctx_timeout, cfg.Mongo.URI, cfg.Mongo.DBName)
	if err != nil {
		log.Fatal(err)
	}

	// Modules
	modules := []Module{
		&users.Init{},
		&products.Init{},
	}

	opts := []bot.Option{
		bot.WithMiddlewares(),
	}
	// Telegram Bot
	b, err := bot.New(cfg.Telegram.BotToken, opts...)
	if err != nil {
		log.Fatal(err)
	}

	go func() {
		for _, m := range modules {
			go m.Register(ctx, b, mongoClient.Database)
		}
	}()

	go WaitShutdown(ctx)

	b.Start(ctx)
}
