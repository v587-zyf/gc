package rdb_cluster

import (
	"context"
	"testing"

	"github.com/redis/go-redis/v9"
)

func TestCanUnlock(t *testing.T) {
	now := int64(1000)
	if canUnlock("sid", "sid::1000", now) != true {
		t.Fatal("same sid should unlock")
	}
	if canUnlock("sid", "other::990", now) != false {
		t.Fatal("other sid before expiry must not unlock")
	}
	if canUnlock("sid", "other::980", now) != true {
		t.Fatal("expired lock should be unlockable")
	}
	if canUnlock("sid", "sid", now) != false {
		t.Fatal("malformed token must return false")
	}
}

func TestLocksCanceledCtx(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	r := &RedisCluster{
		ctx:    ctx,
		client: redis.NewClusterClient(&redis.ClusterOptions{Addrs: []string{"127.0.0.1:1"}}),
	}
	defer r.Close()
	if r.Locks("tok", "key") {
		t.Fatal("Locks should fail on canceled ctx")
	}
}

func TestPackageNilSafe(t *testing.T) {
	if Get() != nil || GetCtx() != nil {
		t.Fatal("nil-safe accessors expected before Init")
	}
	if GetLocker("t", "k") != nil || UnLocks("t", "k") {
		t.Fatal("nil-safe package funcs before Init")
	}
}

func TestNilReceiverAndUninitializedLocks(t *testing.T) {
	var nilR *RedisCluster
	if nilR.Locks("t", "k") || nilR.UnLocks("t", "k") {
		t.Fatal("nil receiver should return false")
	}
	r := NewRedisCluster()
	if r.Locks("t", "k") || r.UnLocks("t", "k") {
		t.Fatal("uninitialized client should return false")
	}
	r.Close()
}
