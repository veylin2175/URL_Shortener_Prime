package redisClient

import (
	"URL_Shortener_Prime/internal/config"
	"errors"
	"fmt"
	"github.com/go-redis/redis"
	"time"
)

type Redis struct {
	rdb *redis.Client
	ttl time.Duration
}

func InitRedis(redisCfg *config.Redis) (*Redis, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:         redisCfg.Addr,
		Password:     redisCfg.Password,
		DB:           redisCfg.DB,
		DialTimeout:  redisCfg.DialTimeout,
		ReadTimeout:  redisCfg.ReadTimeout,
		WriteTimeout: redisCfg.WriteTimeout,
		PoolSize:     redisCfg.PoolSize,
		PoolTimeout:  redisCfg.PoolTimeout,
	})

	_, err := rdb.Ping().Result()
	if err != nil {
		return nil, fmt.Errorf("couldn't connect to Redis: %v", err)
	}

	return &Redis{
		rdb: rdb,
		ttl: redisCfg.TTL,
	}, nil
}

func (r *Redis) SaveURL(urlToSave, alias string) error {
	return r.rdb.Set(fmt.Sprintf("alias:%s", alias), urlToSave, r.ttl).Err()
}

func (r *Redis) GetURL(alias string) (string, error) {
	url, err := r.rdb.Get(fmt.Sprintf("alias:%s", alias)).Result()
	if errors.Is(err, redis.Nil) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("redis get error: %w", err)
	}
	return url, nil
}

func (r *Redis) Close() error {
	err := r.rdb.Close()
	if err != nil {
		return err
	}
	return nil
}
