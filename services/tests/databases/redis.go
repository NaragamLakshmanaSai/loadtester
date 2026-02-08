package database

import (
	"context"
	"log"
	"sync"

	"github.com/NaragamLakshmanaSai/traya/config"
	"github.com/go-redis/cache/v8"
	"github.com/go-redis/redis/v8"
)

var redisDefaultClient *redis.Client
var redisDefaultOnce sync.Once

var redisCache *cache.Cache
var redisCacheOnce sync.Once

func GetRedisDefaultClient(cfg config.Config) *redis.Client {

	log.Println("Connecting to Redis...", cfg.RedisUri)

	redisDefaultOnce.Do(func() {
		redisClientOptions, err := redis.ParseURL(cfg.RedisUri)
		if err != nil {
			log.Println("Error parsing Redis URI")
			panic(err)
		}
		redisDefaultClient = redis.NewClient(redisClientOptions)
	})

	return redisDefaultClient
}

func CheckRedisConnection(cfg config.Config) *redis.Client {
	redisClient := GetRedisDefaultClient(cfg)
	err := redisClient.Ping(context.Background()).Err()
	if err != nil {
		log.Println("Error Connecting to Redis!")
		panic(err)
	}

	log.Println("Connected to Redis!")

	return redisClient
}
