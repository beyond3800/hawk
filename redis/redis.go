package redis

import (
	"context"

	Redis "github.com/beyond3800/hawk/internal/bootstrap/redis"
	"github.com/redis/go-redis/v9"
)


func Get(key string) ([]byte, error){
	return Redis.Rdb.LPop(context.Background(),key).Bytes()
}

func Set(key string, data any) error{
	return Redis.Rdb.RPush(context.Background(),key,data).Err()
}

func Delete(key string, data any) error{
	return Redis.Rdb.LRem(context.Background(), key, 1, data).Err()
}

// func Paginate(key string, page int, pageSize int) (int, int){
// 	start := (page - 1) * pageSize
// 	end := start + pageSize - 1
// 	return start, end
// }

func Cache() redis.Client{
	return *Redis.Rdb
}