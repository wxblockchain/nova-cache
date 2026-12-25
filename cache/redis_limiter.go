package cache

import (
	"context"
	"github.com/china-wanxiang-blockchain/nova-cache/cache/ratelimit"
)

const (
	limitScript = `redis.replicate_commands()

local tokens_key = KEYS[1]
local timestamp_key = KEYS[2]
--redis.log(redis.LOG_WARNING, "tokens_key " .. tokens_key)

local rate = tonumber(ARGV[1])
local capacity = tonumber(ARGV[2])
local now = redis.call('TIME')[1]
local requested = tonumber(ARGV[3])

local fill_time = capacity/rate
local ttl = math.floor(fill_time*2)

--redis.log(redis.LOG_WARNING, "rate " .. ARGV[1])
--redis.log(redis.LOG_WARNING, "capacity " .. ARGV[2])
--redis.log(redis.LOG_WARNING, "now " .. now)
--redis.log(redis.LOG_WARNING, "requested " .. ARGV[3])
--redis.log(redis.LOG_WARNING, "filltime " .. fill_time)
--redis.log(redis.LOG_WARNING, "ttl " .. ttl)

local last_tokens = tonumber(redis.call("get", tokens_key))
if last_tokens == nil then
  last_tokens = capacity
end
--redis.log(redis.LOG_WARNING, "last_tokens " .. last_tokens)

local last_refreshed = tonumber(redis.call("get", timestamp_key))
if last_refreshed == nil then
  last_refreshed = 0
end
--redis.log(redis.LOG_WARNING, "last_refreshed " .. last_refreshed)

local delta = math.max(0, now-last_refreshed)
local filled_tokens = math.min(capacity, last_tokens+(delta*rate))
local allowed = filled_tokens >= requested
local new_tokens = filled_tokens
local allowed_num = 0
if allowed then
  new_tokens = filled_tokens - requested
  allowed_num = 1
end

--redis.log(redis.LOG_WARNING, "delta " .. delta)
--redis.log(redis.LOG_WARNING, "filled_tokens " .. filled_tokens)
--redis.log(redis.LOG_WARNING, "allowed_num " .. allowed_num)
--redis.log(redis.LOG_WARNING, "new_tokens " .. new_tokens)

if ttl > 0 then
  redis.call("setex", tokens_key, ttl, new_tokens)
  redis.call("setex", timestamp_key, ttl, now)
end

-- return { allowed_num, new_tokens, capacity, filled_tokens, requested, new_tokens }
return { allowed_num, new_tokens }`
)

// Allow 允许请求
// 参数
//   ctx - 上下文
//   key - 限流的key
//   cfg - 限流配置
// 返回
//   bool - true 允许访问 false 禁止访问
//   error - 失败时返回
func (r *redisCache) Allow(ctx context.Context, key string, cfg *ratelimit.Config) (bool, error) {
	if cfg == nil {
		return true, nil
	}

	ret, err := r.instance.Eval(ctx, limitScript, []string{key + ".tokens", key + ".timestamp"},
		cfg.ReplenishRate, cfg.BurstCapacity, cfg.RequestedTokens).Slice()
	if err != nil {
		r.logger.WithError(err).WithField("key", key).Error("fail to allow")
		return false, err
	}

	if len(ret) == 0 {
		return false, nil
	}
	switch ret[0].(type) {
	case int64:
		v := ret[0].(int64)
		return v > 0, nil
	case float64:
		v := ret[0].(float64)
		return v > 0, nil
	}
	return false, nil
}
