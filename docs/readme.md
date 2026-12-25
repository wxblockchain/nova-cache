
# 使用说明

```go
// 1. 初始化
instance, err := cache.New(projectName, serviceName, Config, logger)
// 处理err

// 2. 使用 ,示例
instance.Set/Expire/Get/TTL等
//另外instance还支持Global的前缀接口，Global前缀接口针对的是整个项目共享key操作
```

```go
type Cache interface {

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
}
```