package ratelimit

//Config 限流配置
//ReplenishRate, 补充速率是每秒补充token的个数
//BurstCapacity, 最大容量，即允许最大的token数量
//RequestedTokens, 每个请求消耗的token数量
type Config struct {
	ReplenishRate   int64 `json:"replenish_rate" mapstructure:"replenish_rate"`     //token补充速率, 每秒
	BurstCapacity   int64 `json:"burst_capacity" mapstructure:"burst_capacity"`     //最大容量
	RequestedTokens int64 `json:"requested_tokens" mapstructure:"requested_tokens"` //每个请求消耗token
}
