package cache

import (
	"context"
	"errors"
	"github.com/china-wanxiang-blockchain/nova-common/logger"
	"github.com/goccy/go-json"
	"github.com/redis/go-redis/v9"
	"strings"
	"time"
)

func newRedis(cfg *Config, logger logger.Logger) (Cache, error) {
	var instance redis.UniversalClient
	if cfg.Mode == Cluster {
		instance = redis.NewClusterClient(&redis.ClusterOptions{
			Addrs:    strings.Split(cfg.Addrs, ","),
			Username: cfg.Username,
			Password: cfg.Password,
		})
	} else {
		instance = redis.NewClient(&redis.Options{
			Addr:     cfg.Addrs,
			Username: cfg.Username,
			Password: cfg.Password,
			DB:       cfg.Db,
		})
	}
	return &redisCache{
		instance: instance,
		logger:   logger,
	}, nil
}

type redisCache struct {
	instance redis.UniversalClient
	logger   logger.Logger
}

// Set
// 参数
//   ctx - 上下文
//   key - 缓存的key
//   value - 要缓存的值
//   ttl - 过期时间
// 返回
//   error - 设置error时返回
func (r *redisCache) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	v, err := json.Marshal(value)
	if err != nil {
		return err
	}

	return r.instance.Set(ctx, key, string(v), ttl).Err()
}

// SetNx 不存在时设置
// 参数
//   ctx - 上下文
//   key - 缓存的key
//   value - 缓存的值
//   ttl - 过期时间
// 返回
//   bool - 返回是否设置成功
//   error - 设置error时返回
func (r *redisCache) SetNx(ctx context.Context, key string, value interface{}, ttl time.Duration) (bool, error) {
	v, err := json.Marshal(value)
	if err != nil {
		return false, err
	}
	return r.instance.SetNX(ctx, key, string(v), ttl).Result()
}

// Get 根据key获取缓存值
// 参数
//   ctx - 上下文
//   key - 缓存的key
//   value - 接收value，需要传指针
// 返回
//   error - 获取失败时返回
func (r *redisCache) Get(ctx context.Context, key string, value any) error {
	result, err := r.instance.Get(ctx, key).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return ErrEntryNotFound
		}
		r.logger.WithError(err).WithField("key", key).Error("get from redis failed")
		return err
	}
	r.logger.Info("get from redis success:", result)

	err = json.Unmarshal([]byte(result), &value)
	if err != nil {
		r.logger.WithError(err).WithField("key", key).Error("failed to unmarshal value")
		return err
	}
	return nil
}

// Exists 判断key是否存在
// 参数
//   ctx - 上下文
//   key - 缓存的key
// 返回
//   bool - 返回是否存在
//   error - 失败时返回
func (r *redisCache) Exists(ctx context.Context, key string) (bool, error) {
	result, err := r.instance.Exists(ctx, key).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return false, nil
		}
		return false, err
	}
	return result == 1, nil
}

// Del 删除缓存
// 参数
//   ctx - 上下文
//   key - 缓存的key
// 返回
//   error - 删除error时返回
func (r *redisCache) Del(ctx context.Context, key string) error {
	return r.instance.Del(ctx, key).Err()
}

// Incr 自增
// 参数
//   ctx - 上下文
//   key - 缓存的key
// 返回
//   int64 - 当前值
//   error - 失败时返回
func (r *redisCache) Incr(ctx context.Context, key string) (int64, error) {
	return r.instance.Incr(ctx, key).Result()
}

// TTL 获取key的剩余时间
// 参数
//   ctx - 上下文
//   key - 缓存的key
// 返回
//   time.Duration - 剩余有效时间
//   error - 失败时返回
func (r *redisCache) TTL(ctx context.Context, key string) (time.Duration, error) {
	result, err := r.instance.TTL(ctx, key).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return 0, ErrEntryNotFound
		}
		return 0, err
	}
	return result, nil
}

//Expire 过期时间
// 参数
//   ctx - 上下文
//   key - 缓存的key
//   duration - 过期时间
// 返回
//   error - 失败时返回
func (r *redisCache) Expire(ctx context.Context, key string, duration time.Duration) error {
	err := r.instance.Expire(ctx, key, duration).Err()
	if err != nil && errors.Is(err, redis.Nil) {
		return ErrEntryNotFound
	}
	return err
}

//Close 关闭缓存
// 参数
//   ctx - 上下文
func (r *redisCache) Close(ctx context.Context) error {
	return r.instance.Close()
}

func (r *redisCache) Ping(ctx context.Context) error {
	return r.instance.Ping(ctx).Err()
}
