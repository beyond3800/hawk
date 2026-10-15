package redis

import (
	"fmt"
	"strconv"

	"github.com/beyond3800/hawk/internal/env"
	"github.com/redis/go-redis/v9"
)



func ConnectRedis() (error) { 
	
	redisDb,_:= env.Get("REDIS_DB")
	dbInt, err := strconv.Atoi(redisDb)
	redisAddr,_ := env.Get("REDIS_ADDR")
	redisPwd,_ := env.Get("REDIS_PASSWORD")
	if err != nil{
		return fmt.Errorf("A number is needed not a string")
	}
	rdb := redis.NewClient(&redis.Options{
		Addr: redisAddr,
		Password: redisPwd,
		DB: dbInt,
	})

	Rdb = rdb
	return nil
}