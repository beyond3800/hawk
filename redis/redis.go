package redis

import (
	"context"

	"github.com/beyond3800/hawk/internal/bootstrap/redis"
)


func Get(key string) ([]byte, error){
	return redis.Rdb.LPop(context.Background(),key).Bytes()
}

func Set(key string, data any) error{
	return redis.Rdb.RPush(context.Background(),key,data).Err()
}

func Delete(key string, data any) error{
	return redis.Rdb.LRem(context.Background(), key, 1, data).Err()
}