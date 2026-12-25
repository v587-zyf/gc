package db_model

import (
	"context"

	"github.com/v587-zyf/gc/iface"
	"gopkg.in/gorp.v1"
)

// defDb 在包初始化时创建，允许业务在 init() 中先 Register 再调用 Init 配置数据源。
var defDb = NewDBModelMap()

func Init(ctx context.Context, opts ...any) (err error) {
	return defDb.Init(ctx, opts...)
}

func Register(dbKey string, model iface.IDBModel, initer func(dbMap *gorp.DbMap)) {
	defDb.Register(dbKey, model, initer)
}

func Start() error {
	return defDb.Start()
}
