package databases

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type MongoClient struct {
	Client   *mongo.Client
	Database *mongo.Database
}

func NewMongoClient(ctx context.Context, uri, dbName string) (*MongoClient, error) {

	opt := options.Client().ApplyURI(uri)
	opt.SetMaxPoolSize(20)
	opt.SetMinPoolSize(5)
	opt.SetRetryReads(false)
	opt.SetRetryWrites(false)

	ctx2, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	c, err := mongo.Connect(ctx2, opt)

	if err != nil {
		return nil, err
	}

	// Test Connections
	if err := c.Ping(ctx, nil); err != nil {
		return nil, err
	}

	return &MongoClient{Client: c, Database: c.Database(dbName)}, nil
}
