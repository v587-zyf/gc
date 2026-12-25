package rdb_cluster

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/v587-zyf/gc/log"
	"github.com/v587-zyf/gc/utils"
	"go.uber.org/zap"
)

type RedisCluster struct {
	options *RedisClusterOption
	client  *redis.ClusterClient

	ctx    context.Context
	cancel context.CancelFunc
}

func NewRedisCluster() *RedisCluster {
	rs := &RedisCluster{
		options: NewRedisClusterOption(),
	}

	return rs
}

func (r *RedisCluster) Init(ctx context.Context, opts ...any) (err error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if r.cancel != nil {
		r.cancel()
	}
	r.ctx, r.cancel = context.WithCancel(ctx)
	for _, opt := range opts {
		switch o := opt.(type) {
		case Option:
			o(r.options)
		case func(*RedisClusterOption):
			o(r.options)
		}
	}
	r.client = redis.NewClusterClient(&redis.ClusterOptions{
		Username:        r.options.username,
		Addrs:           r.options.addrs,  // 集群地址
		PoolSize:        3000,             // 连接池大小
		MaxRetries:      10,               // 最大重试次数
		MinIdleConns:    60,               // 最小空闲连接
		PoolTimeout:     10 * time.Second, // 获取连接超时时间
		ConnMaxLifetime: 60 * time.Second, // 连接最大存活时间
		DialTimeout:     15 * time.Second, // 连接建立超时
		ReadTimeout:     7 * time.Second,  // 读超时
		WriteTimeout:    7 * time.Second,  // 写超时
		Password:        r.options.pwd,    // redis 密码
	})

	if err = r.client.Ping(r.ctx).Err(); err != nil {
		log.Error("redis cluster ping err", zap.Error(err))
		_ = r.client.Close()
		r.client = nil
		return
	}

	return nil
}

func (r *RedisCluster) Close() {
	if r.cancel != nil {
		r.cancel()
	}
	if r.client != nil {
		_ = r.client.Close()
	}
}

func (r *RedisCluster) Get() any {
	return r.client
}

func (r *RedisCluster) GetCtx() context.Context {
	return r.ctx
}

func (r *RedisCluster) Locks(token string, keys string) bool {
	if r == nil || r.client == nil {
		return false
	}
	ctx := r.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	for i := 0; i < 10; i++ {
		if ctx.Err() != nil {
			return false
		}
		ok, err := r.client.SetNX(ctx, keys, token, time.Second*15).Result()
		if err != nil {
			log.Error("redis setnx err", zap.String("redisKey", keys), zap.String("redisValue", token), zap.Error(err))
			return false
		}

		if ok {
			return true
		}

		timer := time.NewTimer(time.Millisecond * 200)
		select {
		case <-timer.C:
		case <-ctx.Done():
			timer.Stop()
			return false
		}
	}

	log.Error("wait long time, lock err", zap.String("redisKey", keys), zap.String("redisValue", token))
	return false
}

// canUnlock 判断当前持有者是否允许释放锁：token 匹配或锁已超过 15s。
func canUnlock(sid string, token string, now int64) bool {
	tokenArray := strings.SplitN(token, "::", 2)
	if len(tokenArray) != 2 {
		return false
	}
	if tokenArray[0] == sid {
		return true
	}
	ts := utils.StrToInt64(tokenArray[1])
	if ts == 0 {
		if v, err := strconv.ParseInt(tokenArray[1], 10, 64); err == nil {
			ts = v
		}
	}
	return now >= ts+15
}

func (r *RedisCluster) UnLocks(sid string, keys string) bool {
	if r == nil || r.client == nil {
		return false
	}
	ctx := r.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	token, err := r.client.Get(ctx, keys).Result()
	if err != nil {
		log.Error("redis get err", zap.String("redisKey", keys), zap.Error(err))
		return false
	}

	if !canUnlock(sid, token, time.Now().Unix()) {
		return false
	}

	err = r.client.Del(ctx, keys).Err()
	if err != nil {
		log.Error("redis del err", zap.String("redisKey", keys), zap.Error(err))
		return false
	}

	return true
}
