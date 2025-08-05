package mongodb

import (
	"context"
	"fmt"
	"os"

	"github.com/avelinoRSN/fullcycle-auction/configuration/logger"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)


const (
	MONGO_DB_URL = "MONGODB_URI"
	MONGO_DB     = "MONGODB_DATABASE"
)

func NewMongoDBConnection(ctx context.Context) (*mongo.Database, error) {
	mongoURL := os.Getenv(MONGO_DB_URL)
	mongoDatabase := os.Getenv(MONGO_DB)

	logger.Info("Connecting to MongoDB with URL: " + mongoURL)
	logger.Info("Using database: " + mongoDatabase)
	
	// Verifica se as variáveis estão vazias
	if mongoURL == "" {
		logger.Error("MONGODB_URI environment variable is empty", nil)
		return nil, fmt.Errorf("MONGODB_URI environment variable is empty")
	}
	
	if mongoDatabase == "" {
		logger.Error("MONGODB_DATABASE environment variable is empty", nil)
		return nil, fmt.Errorf("MONGODB_DATABASE environment variable is empty")
	}

	client, err := mongo.Connect(context.Background(), options.Client().ApplyURI(mongoURL))
	if err != nil {
		logger.Error("Error trying to connect to mongodb database", err)
		return nil, err
	}

	if err := client.Ping(ctx, nil); err != nil {
		logger.Error("Error trying to ping mongodb database", err)
		return nil, err
	}

	db := client.Database(mongoDatabase)

	return db, nil
}
