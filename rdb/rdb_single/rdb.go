package rdb_single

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

type RedisSingle struct {
	options *RedisSingleOption
	client  *redis.Client

	ctx    context.Context
	cancel context.CancelFunc
}

func NewRedisSingle() *RedisSingle {
	rs := &RedisSingle{
		options: NewRedisSingleOption(),
	}

	return rs
}

func (r *RedisSingle) Init(ctx context.Context, opts ...any) (err error) {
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
		case func(*RedisSingleOption):
			o(r.options)
		}
	}

	r.client = redis.NewClient(&redis.Options{
		Addr:     r.options.addr,
		Username: r.options.username,
		Password: r.options.pwd,
		DB:       0,
		PoolSize: 300,
	})
	if err = r.client.Ping(r.ctx).Err(); err != nil {
		_ = r.client.Close()
		r.client = nil
		return
	}

	return nil
}

func (r *RedisSingle) Close() {
	if r.cancel != nil {
		r.cancel()
	}
	if r.client != nil {
		_ = r.client.Close()
	}
}

func (r *RedisSingle) Get() any {
	return r.client
}

func (r *RedisSingle) GetCtx() context.Context {
	return r.ctx
}

func (r *RedisSingle) Locks(token string, keys string) bool {
	if r == nil || r.client == nil {
		return false
	}
	ctx := r.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	// 最多重试10次，每次间隔 0.2s，锁过期 15s
	for i := 0; i < 10; i++ {
		if ctx.Err() != nil {
			return false
		}
		ok, err := r.client.SetNX(ctx, keys, token, time.Second*15).Result()
		if err != nil {
			// 写错误直接返回
			log.Error("redis setnx err", zap.String("redisKey", keys), zap.String("redisValue", token), zap.Error(err))
			return false
		}

		// 抢锁成功
		if ok {
			return true
		}

		// 未抢锁成功，可能被其他逻辑使用，等待0.2s后再尝试
		timer := time.NewTimer(time.Millisecond * 200)
		select {
		case <-timer.C:
		case <-ctx.Done():
			timer.Stop()
			return false
		}
	}

	log.Error("wait long time, lock err", zap.String("redisKey", keys), zap.String("redisValue", token))
	// 10次尝试后依然抢锁失败，返回加锁失败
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
		// 兼容非标准时间戳，尝试按十进制解析
		if v, err := strconv.ParseInt(tokenArray[1], 10, 64); err == nil {
			ts = v
		}
	}
	return now >= ts+15
}

func (r *RedisSingle) UnLocks(sid string, keys string) bool {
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
