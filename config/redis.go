package config

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
)

var Ctx = context.Background()
func ConnectRedis() *redis.Client { 
	if err := godotenv.Load(); err != nil{
		log.Fatal("Unable to load the neccessery file")
		
	}
	
	dbInt, err := strconv.Atoi(os.Getenv("REDIS_DB"))
	if err != nil{
		log.Fatal("A number is needed not a string")
	}
	rdb := redis.NewClient(&redis.Options{
		Addr: os.Getenv("REDIS_ADDR"),
		Password: os.Getenv("REDIS_PASSWORD"),
		DB: dbInt,
	})
	pong, err := rdb.Ping(Ctx).Result()

	if err != nil{
		log.Fatal("Redis is not working")
		return rdb
	}
	fmt.Println(pong)
	return rdb
}