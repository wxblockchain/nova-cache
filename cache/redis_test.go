package cache

import (
	"context"
	"github.com/china-wanxiang-blockchain/nova-common/logger"
	"os"
	"testing"
	"time"
)

func TestRedisCache(t *testing.T) {
	addr := os.Getenv("NOVA_TEST_REDIS_ADDR")
	if addr == "" {
		t.Skip("Set NOVA_TEST_REDIS_ADDR to run Redis integration tests")
	}
	log := logger.NewLogrus("debug", true, true)
	c, err := newRedis(&Config{
		Addrs: addr,

		Password: os.Getenv("NOVA_TEST_REDIS_PASSWORD"),
	}, log)
	if err != nil {
		t.Fatal(err)
		return
	}
	key := "test:test:test1"
	err = c.Set(context.Background(), key, &redisCacheValue{
		Value: "test",
	}, time.Second)
	if err != nil {
		t.Fatal(err)
		return
	}
	v := redisCacheValue{}
	err = c.Get(context.Background(), key, &v)
	if err != nil {
		t.Fatal(err)
		return
	}
	t.Log("value:", v)
	ttl, err := c.TTL(context.Background(), key)
	if err != nil {
		t.Fatal(err)
		return
	}
	t.Log("ttl:", ttl)
	time.Sleep(time.Second * 2)
	err = c.Get(context.Background(), key, &v)
	if err != nil {
		t.Log(err)
	}
}
