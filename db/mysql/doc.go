package mysql

import (
	"context"
	"gorm.io/gorm"
)

var defDb *Mysql

func Init(ctx context.Context, opts ...any) (err error) {
	defDb = NewMysql()
	if err = defDb.Init(ctx, opts...); err != nil {
		return err
	}

	return nil
}

func GetDB() *gorm.DB {
	if defDb == nil {
		return nil
	}
	return defDb.db
}
func GetCtx() context.Context {
	if defDb == nil {
		return nil
	}
	return defDb.ctx
}

func AddAutoCreateDb(db any) {
	if defDb != nil {
		defDb.AddAutoCreateDb(db)
	}
}
func AutoCreateDbs() (err error) {
	if defDb == nil {
		return nil
	}
	return defDb.AutoCreateDbs()
}
