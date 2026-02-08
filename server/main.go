package main

import (
	"log"
	"net/http"

	"github.com/NaragamLakshmanaSai/traya/config"
	database "github.com/NaragamLakshmanaSai/traya/services/tests/databases"
	queueproducer "github.com/NaragamLakshmanaSai/traya/services/tests/queue_producers"
	"github.com/hibiken/asynq"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Error loading config: %v", err)
	}

	log.Println("Config loaded successfully", cfg)

	// Initialize redis
	redisDb := database.CheckRedisConnection(cfg)

	// Call the ConnectMongoDB function to establish the connection
	mongoClient, err := database.ConnectMongoDB(cfg.MongodbUri)
	if err != nil {
		log.Fatalf("Error connecting to MongoDB: %v", err)
	}

	asynqClient := asynq.NewClient(asynq.RedisClientOpt{
		Addr: "localhost:6379",
	})

	testsQueueProducer := &queueproducer.TestsQueueproducer{
		Client: asynqClient,
	}

	app := &Application{
		Config:             &cfg,
		Redis:              redisDb,
		MongoClient:        mongoClient,
		TestsQueueProducer: testsQueueProducer,
	}

	// Create a new Gin router
	router := gin.Default()

	router.Use(corsMiddleware())

	// Initialize routes
	app.registerRoutes(router)

	// Start the server
	if err := router.Run(cfg.ServerAddress); err != nil {
		log.Fatalf("Error starting server: %v", err)
	}
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		//TODO:: limit the origin when we have fixed origin
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, PATCH, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With, x-api-key")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusOK)
			return
		}
		c.Next()
	}
}
