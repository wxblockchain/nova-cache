package cache

import (
	"context"
	"github.com/china-wanxiang-blockchain/nova-common/logger"
	"testing"
	"time"
)

func TestCacheStruct(t *testing.T) {
	//log := logger.NewLogrus("debug", true, true)

	//c, err := newBigCache(&Config{}, log)

}

func TestBigCache(t *testing.T) {
	log := logger.NewLogrus("debug", true, true)

	c, err := newBigCache(&Config{}, log)
	if err != nil {
		t.Fatal(err)
		return
	}
	key := "test:test"

	err = c.Set(context.Background(), key, "1", time.Second)
	if err != nil {
		t.Fatal(err)
		return
	}
	v := ""
	err = c.Get(context.Background(), key, &v)
	if err != nil {
		t.Fatal(err)
		return
	}
	t.Log("value:", v)
	time.Sleep(2 * time.Second)
	err = c.Get(context.Background(), key, &v)
	if err != nil {
		t.Fatal(err)
		return
	}
	t.Log("value:", v)

}

func TestBigcahe1(t *testing.T) {
	log := logger.NewLogrus("debug", true, true)
	key := "test:test"
	c, err := newBigCache(&Config{}, log)
	_ = c.Set(context.Background(), key, "2", time.Minute)
	cv1 := ""
	err = c.Get(context.Background(), key, &cv1)
	if err != nil {
		t.Fatal(err)
	}
	t.Log("cv1:", time.Now().Format("2006-01-02 15:04:05"), cv1)
	time.Sleep(70 * time.Second)

	err = c.Get(context.Background(), key, &cv1)
	if err != nil {
		t.Fatal(err)
	}
	t.Log("cv1:", time.Now().Format("2006-01-02 15:04:05"), cv1)
}
