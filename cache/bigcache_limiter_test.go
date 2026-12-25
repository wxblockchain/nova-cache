package cache

import (
	"context"
	"github.com/china-wanxiang-blockchain/nova-cache/cache/ratelimit"
	"github.com/china-wanxiang-blockchain/nova-common/logger"
	"testing"
)

func TestLocalLimit1(t *testing.T) {
	log := logger.NewLogrus("debug", true, true)

	key := "test:request_rate_limiter.{limit_test}"

	cfg := &ratelimit.Config{
		RequestedTokens: 30,
		BurstCapacity:   60,
		ReplenishRate:   1,
	}

	c, err := New("example", "test", &Config{
		Addrs:    "",    //redis缓存服务器地址
		Username: "",    //redis缓存服务器用户名
		Password: "",    //redis缓存服务器密码
		Db:       0,     //redis单实例时db
		Mode:     Local, //模式cluster,single,local,auto
	}, log)
	if err != nil {
		t.Fatal(err)
		return
	}
	allow, err := c.Allow(context.Background(), key, cfg)
	if err != nil {
		t.Fatal(err)
		return
	}
	t.Log("allow:", allow)
	allow, err = c.Allow(context.Background(), key, cfg)
	if err != nil {
		t.Fatal(err)
		return
	}
	t.Log("allow:", allow)
	allow, err = c.Allow(context.Background(), key, cfg)
	if err != nil {
		t.Fatal(err)
		return
	}
	t.Log("allow:", allow)
	allow, err = c.Allow(context.Background(), key, cfg)
	if err != nil {
		t.Fatal(err)
		return
	}
	t.Log("allow:", allow)
}
