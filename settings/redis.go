package settings

import (
	"context"
	"github.com/redis/go-redis/v9"
	"github.com/spf13/viper"
)

var rdb *redis.Client

func InitRedis() error {
	rdb = redis.NewClient(&redis.Options{
		Addr:     viper.GetString("redis.host") + ":" + viper.GetString("redis.port"),
		Password: viper.GetString("redis.password"),
		DB:       viper.GetInt("redis.db"),
		PoolSize: viper.GetInt("redis.pool_size"),
	})
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		return err
	}
	return nil
}

func RedisClose() {
	_ = rdb.Close()
}

// GetRedis 返回 Redis 客户端，供黑名单、refresh token 等使用
func GetRedis() *redis.Client {
	return rdb
}
