package main

import (
	"github.com/go-redis/redis/v8"

	"github.com/NaragamLakshmanaSai/traya/config"
	testsDomain "github.com/NaragamLakshmanaSai/traya/services/tests/domain"
	testsHandlers "github.com/NaragamLakshmanaSai/traya/services/tests/handlers"
	authMiddleware "github.com/NaragamLakshmanaSai/traya/services/tests/middleware"
	queueproducer "github.com/NaragamLakshmanaSai/traya/services/tests/queue_producers"
	testRepositories "github.com/NaragamLakshmanaSai/traya/services/tests/repositories"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type Application struct {
	Config             *config.Config
	Redis              *redis.Client
	MongoClient        *mongo.Client
	TestsQueueProducer *queueproducer.TestsQueueproducer
}

// handler initializers
func (app *Application) testsHandler() testsHandlers.TestsHandler {
	return testsHandlers.TestsHandler{
		TestsDomain: &testsDomain.TestsDomain{
			TestRepository: &testRepositories.Test{
				Mongo:  app.MongoClient,
				Config: app.Config,
			},
			TestExeuctionRepository: &testRepositories.TestExecution{
				Mongo:  app.MongoClient,
				Config: app.Config,
			},
			Config:             app.Config,
			RedisClient:        app.Redis,
			TestsQueueProducer: app.TestsQueueProducer,
		},
	}
}

// middleware initializers
func (app *Application) authMiddleware() authMiddleware.AuthMiddleware {
	return authMiddleware.AuthMiddleware{}
}
