package queue

import (
	"github.com/beyond3800/hawk/internal/env"
)


type DriverQueue string

const (
    redisDriver DriverQueue = "REDIS"
    sqlDriver DriverQueue = "MYSQL"
)


func ConfigureQueueDriver() {
    driver, ok := env.Get("QUEUE_DRIVER")

    
    if !ok || driver == "" {
        driver = string(redisDriver)
        env.Set("QUEUE_DRIVER", driver)
        env.Save()
    }
    switch driver {
    case string(redisDriver):
        SetQueueDriver(RedisDriver{})
    case string(sqlDriver):
        SetQueueDriver(MySqlDriver{})
    default:
        SetQueueDriver(RedisDriver{})
    }
    Queue = NewQueue()
}

