package cache

import (
	"context"
	"errors"
	"github.com/china-wanxiang-blockchain/nova-cache/cache/ratelimit"
	"github.com/china-wanxiang-blockchain/nova-common/logger"
	"strings"
	"time"
)

const (
	Keep time.Duration = -1 //不过期
)

type Cache interface {
	//Limiter 限流
	ratelimit.Limiter

	// Set
	// 参数
	//   ctx - 上下文
	//   key - 缓存的key
	//   value - 要缓存的值
	//   ttl - 过期时间
	// 返回
	//   error - 设置error时返回
	Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error

	// SetNx 不存在时设置
	// 参数
	//   ctx - 上下文
	//   key - 缓存的key
	//   value - 缓存的值
	//   ttl - 过期时间
	// 返回
	//   bool - 返回是否设置成功
	//   error - 设置error时返回
	SetNx(ctx context.Context, key string, value interface{}, ttl time.Duration) (bool, error)

	// Get 根据key获取缓存值
	// 参数
	//   ctx - 上下文
	//   key - 缓存的key
	//   value - 接收value，需要传指针
	// 返回
	//   error - 获取失败时返回
	Get(ctx context.Context, key string, value any) error

	// Exists 判断key是否存在
	// 参数
	//   ctx - 上下文
	//   key - 缓存的key
	// 返回
	//   bool - 返回是否存在
	//   error - 失败时返回
	Exists(ctx context.Context, key string) (bool, error)

	// Del 删除缓存
	// 参数
	//   ctx - 上下文
	//   key - 缓存的key
	// 返回
	//   error - 删除error时返回
	Del(ctx context.Context, key string) error

	// Incr 自增
	// 参数
	//   ctx - 上下文
	//   key - 缓存的key
	// 返回
	//   int64 - 当前值
	//   error - 失败时返回
	Incr(ctx context.Context, key string) (int64, error)

	// TTL 获取key的剩余时间
	// 参数
	//   ctx - 上下文
	//   key - 缓存的key
	// 返回
	//   time.Duration - 剩余有效时间
	//   error - 失败时返回
	TTL(ctx context.Context, key string) (time.Duration, error)

	//Expire 过期时间
	// 参数
	//   ctx - 上下文
	//   key - 缓存的key
	//   duration - 过期时间
	// 返回
	//   error - 失败时返回
	Expire(ctx context.Context, key string, duration time.Duration) error

	//Close 关闭缓存
	// 参数
	//   ctx - 上下文
	Close(ctx context.Context) error

	//Ping 检查缓存是否正常
	Ping(ctx context.Context) error
}

type AdvanceCache interface {
	Cache

	// GlobalSet
	// 参数
	//   ctx - 上下文
	//   key - 缓存的key
	//   value - 要缓存的值
	//   ttl - 过期时间
	// 返回
	//   error - 设置error时返回
	GlobalSet(ctx context.Context, key string, value interface{}, ttl time.Duration) error

	// GlobalSetNx 不存在时设置
	// 参数
	//   ctx - 上下文
	//   key - 缓存的key
	//   value - 缓存的值
	//   ttl - 过期时间
	// 返回
	//   bool - 返回是否设置成功
	//   error - 设置error时返回
	GlobalSetNx(ctx context.Context, key string, value interface{}, ttl time.Duration) (bool, error)

	// GlobalGet
	// 参数
	//   ctx - 上下文
	//   key - 缓存的key
	//   value - 返回值接收, 传指针
	// 返回
	//   error - get error时返回
	GlobalGet(ctx context.Context, key string, value any) error

	// GlobalExists 判断全局key是否存在
	// 参数
	//   ctx - 上下文
	//   key - 缓存的key
	// 返回
	//   bool - 返回是否存在
	//   error - 失败时返回
	GlobalExists(ctx context.Context, key string) (bool, error)

	// GlobalDel 删除缓存
	// 参数
	//   ctx - 上下文
	//   key - 缓存的key
	// 返回
	//   error - 删除失败时返回
	GlobalDel(ctx context.Context, key string) error

	// GlobalIncr 自增
	// 参数
	//   ctx - 上下文
	//   key - 缓存的key
	// 返回
	//   int64 - 当前值
	//   error - 失败时返回
	GlobalIncr(ctx context.Context, key string) (int64, error)

	// GlobalTTL 获取key的剩余时间
	// 参数
	//   ctx - 上下文
	//   key - 缓存的key
	// 返回
	//   time.Duration - 剩余有效时间
	//   error - 失败时返回
	GlobalTTL(ctx context.Context, key string) (time.Duration, error)

	//GlobalExpire 过期时间
	// 参数
	//   ctx - 上下文
	//   key - 缓存的key
	//   duration - 过期时间
	// 返回
	//   error - 失败时返回
	GlobalExpire(ctx context.Context, key string, duration time.Duration) error
}

// New 创建缓存
// 参数
//   service - 当前服务名, 不能为空，长度不能超过30
//   cfg - 缓存配置
// 返回
//   AdvanceCache - 缓存实例
//   error - 失败时返回
func New(projectName, serviceName string, cfg *Config, logger logger.Logger) (AdvanceCache, error) {
	serviceName = strings.TrimSpace(serviceName)
	if serviceName == "" {
		return nil, errors.New("service name is empty")
	}
	if len(serviceName) > 30 {
		return nil, errors.New("service name is too long, must be less than 30 characters")
	}
	projectName = strings.TrimSpace(projectName)
	if projectName == "" {
		return nil, errors.New("project name is empty")
	}
	if len(projectName) > 10 {
		return nil, errors.New("project name is too long, must be less than 10 characters")
	}

	mode := detectMode(cfg)
	var instance Cache
	var err error
	switch mode {
	case Single, Cluster:
		instance, err = newRedis(cfg, logger)
	default:
		instance, err = newBigCache(cfg, logger)
	}
	if err != nil {
		return nil, err
	}
	return &cacheHolder{
		serviceName: serviceName,
		projectName: projectName,
		instance:    instance,
	}, nil
}

// detectMode 检测模式
func detectMode(cfg *Config) Mode {
	mode := cfg.Mode
	switch mode {
	case Single, Cluster, Local:
		return mode
	}

	if addrs := strings.TrimSpace(cfg.Addrs); addrs == "" {
		return Local
	} else if strings.Contains(addrs, ",") {
		return Cluster
	}
	return Single
}

type cacheHolder struct {
	serviceName string
	projectName string
	instance    Cache
}

// Allow 允许请求
// 参数
//   ctx - 上下文
//   key - 限流的key
//   cfg - 限流配置
// 返回
//   bool - true 允许访问 false 禁止访问
//   error - 失败时返回
func (c *cacheHolder) Allow(ctx context.Context, key string, cfg *ratelimit.Config) (bool, error) {
	//未提供配置，则返回允许
	if cfg == nil {
		return true, nil
	}
	key = formatLimitKey(c.projectName, c.serviceName, key)
	return c.instance.Allow(ctx, key, cfg)
}

// Set
// 参数
//   ctx - 上下文
//   key - 缓存的key
//   value - 要缓存的值
//   ttl - 过期时间
// 返回
//   error - 设置error时返回
func (c *cacheHolder) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	key = formatKey(c.projectName, c.serviceName, key)
	return c.instance.Set(ctx, key, value, ttl)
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
func (c *cacheHolder) SetNx(ctx context.Context, key string, value interface{}, ttl time.Duration) (bool, error) {
	key = formatKey(c.projectName, c.serviceName, key)
	return c.instance.SetNx(ctx, key, value, ttl)
}

// Get
// 参数
//   ctx - 上下文
//   key - 缓存的key
//   value - 接收value，需要传指针
// 返回
//   error - 获取失败时返回
func (c *cacheHolder) Get(ctx context.Context, key string, value any) error {
	key = formatKey(c.projectName, c.serviceName, key)
	return c.instance.Get(ctx, key, value)
}

// Exists 判断key是否存在
// 参数
//   ctx - 上下文
//   key - 缓存的key
// 返回
//   bool - 返回是否存在
//   error - 失败时返回
func (c *cacheHolder) Exists(ctx context.Context, key string) (bool, error) {
	key = formatKey(c.projectName, c.serviceName, key)
	return c.instance.Exists(ctx, key)
}

// Del 删除缓存
// 参数
//   ctx - 上下文
//   key - 缓存的key
// 返回
//   error - 删除error时返回
func (c *cacheHolder) Del(ctx context.Context, key string) error {
	key = formatKey(c.projectName, c.serviceName, key)
	return c.instance.Del(ctx, key)
}

// Incr 自增
// 参数
//   ctx - 上下文
//   key - 缓存的key
// 返回
//   int64 - 当前值
//   error - 失败时返回
func (c *cacheHolder) Incr(ctx context.Context, key string) (int64, error) {
	key = formatKey(c.projectName, c.serviceName, key)
	return c.instance.Incr(ctx, key)
}

// TTL 获取key的剩余时间
// 参数
//   ctx - 上下文
//   key - 缓存的key
// 返回
//   time.Duration - 剩余有效时间
//   error - 失败时返回
func (c *cacheHolder) TTL(ctx context.Context, key string) (time.Duration, error) {
	key = formatKey(c.projectName, c.serviceName, key)
	return c.instance.TTL(ctx, key)
}

//Close 关闭缓存
// 参数
//   ctx - 上下文
func (c *cacheHolder) Close(ctx context.Context) error {
	return c.instance.Close(ctx)
}

//Expire 过期时间
// 参数
//   ctx - 上下文
//   key - 缓存的key
//   duration - 过期时间
// 返回
//   error - 失败时返回
func (c *cacheHolder) Expire(ctx context.Context, key string, duration time.Duration) error {
	key = formatKey(c.projectName, c.serviceName, key)
	return c.instance.Expire(ctx, key, duration)
}

//Ping 检查缓存是否正常
func (c *cacheHolder) Ping(ctx context.Context) error {
	return c.instance.Ping(ctx)
}

// GlobalSet
// 参数
//   ctx - 上下文
//   key - 缓存的key
//   value - 要缓存的值
//   ttl - 过期时间
// 返回
//   error - 设置error时返回
func (c *cacheHolder) GlobalSet(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	key = formatKey(c.projectName, Global, key)
	return c.instance.Set(ctx, key, value, ttl)
}

// GlobalSetNx 不存在时设置
// 参数
//   ctx - 上下文
//   key - 缓存的key
//   value - 缓存的值
//   ttl - 过期时间
// 返回
//   bool - 返回是否设置成功
//   error - 设置error时返回
func (c *cacheHolder) GlobalSetNx(ctx context.Context, key string, value interface{}, ttl time.Duration) (bool, error) {
	key = formatKey(c.projectName, Global, key)
	return c.instance.SetNx(ctx, key, value, ttl)
}

// GlobalGet
// 参数
//   ctx - 上下文
//   key - 缓存的key
//   value - 返回值接收, 传指针
// 返回
//   error - get error时返回
func (c *cacheHolder) GlobalGet(ctx context.Context, key string, value any) error {
	key = formatKey(c.projectName, Global, key)
	return c.instance.Get(ctx, key, value)
}

// GlobalExists 判断全局key是否存在
// 参数
//   ctx - 上下文
//   key - 缓存的key
// 返回
//   bool - 返回是否存在
//   error - 失败时返回
func (c *cacheHolder) GlobalExists(ctx context.Context, key string) (bool, error) {
	key = formatKey(c.projectName, Global, key)
	return c.instance.Exists(ctx, key)
}

// GlobalDel 删除缓存
// 参数
//   ctx - 上下文
//   key - 缓存的key
// 返回
//   error - 删除失败时返回
func (c *cacheHolder) GlobalDel(ctx context.Context, key string) error {
	key = formatKey(c.projectName, Global, key)
	return c.instance.Del(ctx, key)
}

// GlobalIncr 自增
// 参数
//   ctx - 上下文
//   key - 缓存的key
// 返回
//   int64 - 当前值
//   error - 失败时返回
func (c *cacheHolder) GlobalIncr(ctx context.Context, key string) (int64, error) {
	key = formatKey(c.projectName, Global, key)
	return c.instance.Incr(ctx, key)
}

// GlobalTTL 获取key的剩余时间
// 参数
//   ctx - 上下文
//   key - 缓存的key
// 返回
//   time.Duration - 剩余有效时间
//   error - 失败时返回
func (c *cacheHolder) GlobalTTL(ctx context.Context, key string) (time.Duration, error) {
	key = formatKey(c.projectName, Global, key)
	return c.instance.TTL(ctx, key)
}

//GlobalExpire 过期时间
// 参数
//   ctx - 上下文
//   key - 缓存的key
//   duration - 过期时间
// 返回
//   error - 失败时返回
func (c *cacheHolder) GlobalExpire(ctx context.Context, key string, duration time.Duration) error {
	key = formatKey(c.projectName, Global, key)
	return c.instance.Expire(ctx, key, duration)
}

func formatKey(project, service, key string) string {
	return project + ":" + service + ":" + key
}

func formatLimitKey(project, service, key string) string {
	//use `{}` around keys to use Redis Key Hash tag
	return project + ":" + service + ":request_rate_limiter.{" + key + "}"
}
