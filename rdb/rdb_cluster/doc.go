package rdb_cluster

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

var defRedis *RedisCluster

func InitCluster(ctx context.Context, opts ...any) (err error) {
	defRedis = NewRedisCluster()
	if err = defRedis.Init(ctx, opts...); err != nil {
		return err
	}

	return nil
}

func Get() *redis.ClusterClient {
	if defRedis == nil {
		return nil
	}
	client, _ := defRedis.Get().(*redis.ClusterClient)
	return client
}

func GetCtx() context.Context {
	if defRedis == nil {
		return nil
	}
	return defRedis.GetCtx()
}

// GetLocker 分布式锁：抢锁成功返回 Locker，失败返回 nil。
func GetLocker(token string, keys string) *Locker {
	if defRedis == nil {
		return nil
	}
	uk := fmt.Sprint("{lock}", keys)
	if !defRedis.Locks(fmt.Sprint(token, "::", time.Now().Unix()), uk) {
		return nil
	}

	return &Locker{
		keys: uk,
		rdb:  defRedis,
		sid:  token,
	}
}

func UnLocks(sid string, keys string) bool {
	if defRedis == nil {
		return false
	}
	return defRedis.UnLocks(sid, keys)
}
