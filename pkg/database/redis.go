package database

import (
	"context"
	"log"
	"github.com/redis/go-redis/v9"
)

var RDB *redis.Client
var Ctx = context.Background()

func InitRedis(addr string, password string, db int) {
	RDB = redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})

	// 测试连接是否正常
	if err := RDB.Ping(Ctx).Err(); err != nil {
		log.Fatalf("Redis 连接失败: %v", err)
	}
}
