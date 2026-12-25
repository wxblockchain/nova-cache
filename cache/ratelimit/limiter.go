package ratelimit

import "context"

type Limiter interface {

	// Allow 允许请求
	// 参数
	//   ctx - 上下文
	//   key - 限流的key
	//   cfg - 限流配置
	// 返回
	//   bool - true 允许访问 false 禁止访问
	//   error - 失败时返回
	Allow(ctx context.Context, key string, cfg *Config) (bool, error)
}
