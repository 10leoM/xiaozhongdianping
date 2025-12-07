package db

import (
	"context"
	"fmt"
	"mydianping/backed/config"

	"github.com/go-redsync/redsync/v4"
	"github.com/go-redsync/redsync/v4/redis/goredis/v9"
	"github.com/redis/go-redis/v9"
)

var RedisDb *redis.Client

var Rs *redsync.Redsync

func NewRedis(cfg *config.RedisSetting) (*redis.Client, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     cfg.Host,
		Password: cfg.Password,
		PoolSize: cfg.PoolSize,
	})

	val, err := client.Ping(context.Background()).Result()
	if err != nil {
		return nil, err
	}
	fmt.Printf("redis ping 结果: %s\n", val)

	// 创建redsync的客户端连接池
	pool := goredis.NewPool(client)
	// 创建redsync实例
	Rs = redsync.New(pool)

	return client, nil
}

func InitRedis(cfg *config.RedisSetting) *redis.Client {
	redisDb, err := NewRedis(cfg)
	if err != nil {
		panic(err)
	}
	return redisDb
}
