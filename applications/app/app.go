package app

import (
	"assterisk/applications/config"
	"assterisk/applications/databases"
	"assterisk/applications/modules/users"

	"context"
	"log"

	"github.com/go-telegram/bot"
	"go.mongodb.org/mongo-driver/mongo"
)

type Module interface {
	Register(*bot.Bot, *mongo.Database)
}

type App struct {
	ctx    context.Context
	cancel context.CancelFunc
}

func New() *App {
	ctx, cancel := context.WithCancel(context.Background())
	return &App{ctx: ctx, cancel: cancel}
}

func (a *App) Run() {
	cfg, err := config.Load("configs.yaml")
	if err != nil {
		log.Fatal("failed to load config:", err)
	}
	// Database
	mongoClient, err := databases.NewMongoClient(a.ctx, cfg.Mongo.URI, cfg.Mongo.DBName)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("Mongo Connected")

	// Modules
	modules := []Module{
		&users.Init{},
	}

	opts := []bot.Option{
		bot.WithMiddlewares(),
	}
	// Telegram Bot
	b, err := bot.New(cfg.Telegram.BotToken, opts...)
	if err != nil {
		log.Fatal(err)
	}

	for _, m := range modules {
		m.Register(b, mongoClient.Database)
	}

	go WaitShutdown(a.cancel, mongoClient.Client)

	b.Start(a.ctx)
}
