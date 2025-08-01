package cache

// import (
// 	"context"
// 	"os"

// 	log "github.com/sirupsen/logrus"
// 	"github.com/joho/godotenv"
// 	"github.com/redis/go-redis/v9"
// )

// var client *redis.Client

// func init() {
// 	err := godotenv.Load()
// 	if err != nil {
// 		log.Error("Error loading .env file")
// 	}

// 	redisUrl := os.Getenv("REDIS_URL")
// 	opt, err := redis.ParseURL(redisUrl)
// 	if err != nil {
// 		log.Error(err)
// 	}

// 	client = redis.NewClient(opt)

// 	// Ping the Redis server to check connection
// 	ctx := context.Background()
// 	_, err = client.Ping(ctx).Result()
// 	if err != nil {
// 		log.Error("Failed to connect to Redis: " + err.Error())
// 	}
// }

// func GetClient() *redis.Client {
// 	if client == nil {
// 		log.Error("Redis client is not initialized")
// 	}
// 	return client
// }

