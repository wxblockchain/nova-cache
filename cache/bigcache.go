package cache

import (
	"context"
	"errors"
	"github.com/china-wanxiang-blockchain/nova-common/logger"
	"github.com/allegro/bigcache/v3"
	"github.com/goccy/go-json"
	"sync"
	"time"
)

type bigCache struct {
	logger   logger.Logger
	instance *bigcache.BigCache
	mutex    sync.Mutex
	timer    *time.Ticker
	stop     bool
}

type cacheValue struct {
	Expire    time.Duration
	CreatedAt time.Time
	Value     string
}

func newBigCache(cfg *Config, logger logger.Logger) (Cache, error) {
	if cfg == nil {
		return nil, errors.New("config must not be nil")
	}
	if cfg.Shard == 0 {
		cfg.Shard = 1024
	}
	instance, err := bigcache.New(context.Background(), bigcache.Config{
		Shards:             cfg.Shard,
		LifeWindow:         time.Hour * 24 * 365,
		CleanWindow:        time.Minute,
		MaxEntriesInWindow: 500 * 10 * 60,
		MaxEntrySize:       1024,
		StatsEnabled:       true,
		Verbose:            true,
		HardMaxCacheSize:   1024,
		Logger:             logger,
	})
	if err != nil {
		logger.WithError(err).Error("error creating big cache instance")
		return nil, err
	}
	b := &bigCache{
		logger:   logger,
		instance: instance,
		timer:    time.NewTicker(time.Second * 30),
	}
	//启动清理
	go b.cleanWork()
	return b, nil
}

// Set
// 参数
//   ctx - 上下文
//   key - 缓存的key
//   value - 要缓存的值
//   ttl - 过期时间
// 返回
//   error - 设置error时返回
func (b *bigCache) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	if value == nil {
		return nil
	}

	v, err := json.Marshal(value)
	if err != nil {
		return err
	}

	cv := cacheValue{
		CreatedAt: time.Now(),
		Expire:    ttl,
		Value:     string(v),
	}

	v, err = json.Marshal(cv)
	if err != nil {
		b.logger.WithError(err).Error("error serializing value")
		return err
	}
	return b.instance.Set(key, v)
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
func (b *bigCache) SetNx(ctx context.Context, key string, value interface{}, ttl time.Duration) (bool, error) {
	if value == nil {
		return false, errors.New("value must not be nil")
	}
	cv, err := b.get(ctx, key)
	if err != nil && !errors.Is(err, ErrEntryNotFound) {
		b.logger.WithError(err).Error("error getting value")
		return false, err
	}
	if cv != nil {
		//已经存在，返回false
		return false, nil
	}
	err = b.Set(ctx, key, value, ttl)
	return true, err
}

// Get 根据key获取缓存值
// 参数
//   ctx - 上下文
//   key - 缓存的key
//   value - 接收value，需要传指针
// 返回
//   error - 获取失败时返回
func (b *bigCache) Get(ctx context.Context, key string, value any) error {
	if value == nil {
		return errors.New("value must not be nil")
	}
	cv, err := b.get(ctx, key)
	if err != nil {
		if !errors.Is(err, ErrEntryNotFound) {
			b.logger.WithError(err).Error("error getting value")
		}
		return err
	}
	if cv == nil {
		return ErrEntryNotFound
	}
	return json.Unmarshal([]byte(cv.Value), value)
}

// Exists 判断key是否存在
// 参数
//   ctx - 上下文
//   key - 缓存的key
// 返回
//   bool - 返回是否存在
//   error - 失败时返回
func (b *bigCache) Exists(ctx context.Context, key string) (bool, error) {
	_, err := b.get(ctx, key)
	if err != nil {
		if errors.Is(err, ErrEntryNotFound) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// Del 删除缓存
// 参数
//   ctx - 上下文
//   key - 缓存的key
// 返回
//   error - 删除error时返回
func (b *bigCache) Del(ctx context.Context, key string) error {
	return b.instance.Delete(key)
}

// Incr 自增
// 参数
//   ctx - 上下文
//   key - 缓存的key
// 返回
//   int64 - 当前值
//   error - 失败时返回
func (b *bigCache) Incr(ctx context.Context, key string) (int64, error) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	c, err := b.get(ctx, key)
	if err != nil {
		if !errors.Is(err, ErrEntryNotFound) {
			b.logger.WithError(err).Error("error getting value")
			return 0, err
		}
		v := int64(1)
		//不存在则设置成1
		err = b.Set(ctx, key, v, Keep)
		return v, err
	}
	var cnt int64
	err = json.Unmarshal([]byte(c.Value), &cnt)
	if err != nil {
		b.logger.WithError(err).Error("error serializing value")
		return 0, err
	}

	err = b.Set(ctx, key, cnt+1, Keep)
	return cnt, err
}

// TTL 获取key的剩余时间
// 参数
//   ctx - 上下文
//   key - 缓存的key
// 返回
//   time.Duration - 剩余有效时间
//   error - 失败时返回
func (b *bigCache) TTL(ctx context.Context, key string) (time.Duration, error) {
	v, err := b.get(ctx, key)
	if err != nil {
		if !errors.Is(err, ErrEntryNotFound) {
			b.logger.WithError(err).Error("error getting value")
			return 0, err
		}
		return 0, ErrEntryNotFound
	}
	if v.Expire == Keep {
		return Keep, nil
	}
	return v.CreatedAt.Add(v.Expire).Sub(time.Now()), nil
}

//Expire 过期时间
// 参数
//   ctx - 上下文
//   key - 缓存的key
//   duration - 过期时间
// 返回
//   error - 失败时返回
func (b *bigCache) Expire(ctx context.Context, key string, duration time.Duration) error {
	v, err := b.get(ctx, key)
	if err != nil {
		return err
	}
	return b.Set(ctx, key, v, duration)
}

//Close 关闭缓存
// 参数
//   ctx - 上下文
func (b *bigCache) Close(ctx context.Context) error {
	b.stop = true
	return b.instance.Close()
}

//Ping 检查缓存是否正常
func (b *bigCache) Ping(ctx context.Context) error {
	return nil
}

func (b *bigCache) get(ctx context.Context, key string) (*cacheValue, error) {
	v, err := b.instance.Get(key)
	if err != nil {
		if errors.Is(err, bigcache.ErrEntryNotFound) {
			return nil, ErrEntryNotFound
		}
		b.logger.WithError(err).Error("error getting value")
		return nil, err
	}

	cv := &cacheValue{}
	err = json.Unmarshal(v, cv)
	if err != nil {
		b.logger.WithError(err).Error("error deserializing value")
		return nil, err
	}
	if cv.Expire == Keep {
		return cv, nil
	}
	//已经过期了，则返回nil
	if cv.CreatedAt.Add(cv.Expire).Before(time.Now()) {
		_ = b.instance.Delete(key) //删除过期的key
		return nil, ErrEntryNotFound
	}
	return cv, nil
}

func (b *bigCache) cleanWork() {
	for {
		select {
		case <-b.timer.C:
			iterator := b.instance.Iterator()
			for iterator.SetNext() {
				entry, err := iterator.Value()
				if err != nil {
					b.logger.WithError(err).Error("error getting value")
					continue
				}
				cv := cacheValue{}
				err = json.Unmarshal(entry.Value(), &cv)
				if err != nil {
					b.logger.WithError(err).Error("error deserializing value")
					continue
				}
				if cv.Expire == Keep {
					continue
				}
				//删除已经过期的
				if cv.CreatedAt.Add(cv.Expire).Before(time.Now()) {
					_ = b.instance.Delete(entry.Key())
				}
			}
		}
		if b.stop {
			break
		}
	}
	b.timer.Stop()
}
