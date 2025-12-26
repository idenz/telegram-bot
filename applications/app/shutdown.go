package app

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"go.mongodb.org/mongo-driver/mongo"
)

func WaitShutdown(cancel context.CancelFunc, mongoClient *mongo.Client) {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, os.Interrupt, syscall.SIGTERM)
	<-ch

	_ = mongoClient.Disconnect(context.Background())
	cancel()
}
