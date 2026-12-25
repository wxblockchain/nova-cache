package cache

import (
	"context"
	"errors"
	"github.com/china-wanxiang-blockchain/nova-cache/cache/ratelimit"
	"time"
)

// Allow 允许请求
// 参数
//   ctx - 上下文
//   key - 限流的key
//   cfg - 限流配置
// 返回
//   bool - true 允许访问 false 禁止访问
//   error - 失败时返回
func (b *bigCache) Allow(ctx context.Context, key string, cfg *ratelimit.Config) (bool, error) {
	if cfg == nil {
		return true, nil
	}
	b.mutex.Lock()
	defer b.mutex.Unlock()

	tokenKey := key + ":tokens"
	timeKey := key + ":timestamp"

	capacity := cfg.BurstCapacity
	rate := cfg.ReplenishRate
	requestedTokens := cfg.RequestedTokens

	now := time.Now().Unix()

	//容量/补充速率=生命周期
	//ttl=生命周期*3 单位秒
	ttl := time.Duration(capacity/rate) * 3 * time.Second

	//剩余token
	remainTokens, err := b.getRemainTokens(ctx, tokenKey, capacity)
	if err != nil {
		b.logger.WithError(err).WithField("key", key).Error("get remain tokens failed")
		return false, err
	}

	lastRefreshTime, err := b.getLastRefreshTime(ctx, timeKey)
	if err != nil {
		b.logger.WithError(err).WithField("key", key).Error("get last refresh time failed")
		return false, err
	}

	//计算时间流逝
	delta := max(int64(0), now-lastRefreshTime)
	//计算补充token
	filledTokens := min(capacity, remainTokens+(delta*rate))
	b.logger.WithField("key", key).WithField("remain_tokens", remainTokens).
		WithField("filled_tokens", filledTokens).Debug("bigcache rate limit")

	allow := filledTokens >= requestedTokens
	if allow {
		//更新缓存
		remainTokens = filledTokens - requestedTokens
		err = b.Set(ctx, tokenKey, remainTokens, ttl)
		if err != nil {
			b.logger.WithError(err).WithField("key", tokenKey).Error("set failed")
			return false, err
		}
		err = b.Set(ctx, timeKey, now, ttl)
		if err != nil {
			b.logger.WithError(err).WithField("key", timeKey).Error("set failed")
			return false, err
		}
	}

	return allow, nil
}

func (b *bigCache) getRemainTokens(ctx context.Context, tokenKey string, capacity int64) (int64, error) {
	v := int64(0)
	err := b.Get(ctx, tokenKey, &v)
	if err != nil {
		if errors.Is(err, ErrEntryNotFound) {
			return capacity, nil
		} else {
			b.logger.WithError(err).WithField("tokenKey", tokenKey).Warn("get remain tokens failed")
			return 0, err
		}
	}
	return v, nil
}

func (b *bigCache) getLastRefreshTime(ctx context.Context, timestampKey string) (int64, error) {
	v := int64(0)
	err := b.Get(ctx, timestampKey, &v)
	if err != nil {
		if errors.Is(err, ErrEntryNotFound) {
			return 0, nil
		}
		b.logger.WithError(err).WithField("timestampKey", timestampKey).Warn("get last refresh time failed")
		return 0, err
	}
	return v, nil
}
