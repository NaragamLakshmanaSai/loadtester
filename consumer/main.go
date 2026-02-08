package main

import (
	"context"
	"log"
	"time"

	"github.com/NaragamLakshmanaSai/traya/config"
	queueconsumer "github.com/NaragamLakshmanaSai/traya/services/tests/queue_consumers"

	testRepositories "github.com/NaragamLakshmanaSai/traya/services/tests/repositories"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func main() {
	cfg, err := config.LoadConfig()

	_, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	mongoClient, err := mongo.Connect(
		options.Client().ApplyURI(cfg.MongodbUri),
	)
	if err != nil {
		log.Fatalf("failed to connect mongo: %v", err)
	}

	testRepo := &testRepositories.Test{
		Mongo:  mongoClient,
		Config: &cfg,
	}

	testExecutionRepo := &testRepositories.TestExecution{
		Mongo:  mongoClient,
		Config: &cfg,
	}

	consumer := &queueconsumer.TestsQueueConsumer{
		TestRepository:          testRepo,
		TestExecutionRepository: testExecutionRepo,
	}

	log.Println("starting tests queue consumer...")
	consumer.Consumer()
}
