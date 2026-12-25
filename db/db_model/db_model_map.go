package db_model

import (
	"context"
	"database/sql"
	"sync"
	"time"

	"github.com/astaxie/beego/orm"
	"github.com/v587-zyf/gc/enums"
	"github.com/v587-zyf/gc/iface"
	"gopkg.in/gorp.v1"
)

type DBModelMapUnit struct {
	model  iface.IDBModel
	initer func(dbMap *gorp.DbMap)
}

type DBModelMap struct {
	mu sync.RWMutex

	options *DBModelOption

	modelMap map[string][]DBModelMapUnit

	ctx    context.Context
	cancel context.CancelFunc
}

func NewDBModelMap() *DBModelMap {
	m := &DBModelMap{
		options:  NewDBModelOption(),
		modelMap: make(map[string][]DBModelMapUnit),
	}

	return m
}

func (dmm *DBModelMap) Init(ctx context.Context, opts ...any) (err error) {
	if ctx == nil {
		ctx = context.Background()
	}

	dmm.mu.Lock()
	defer dmm.mu.Unlock()

	if dmm.cancel != nil {
		dmm.cancel()
	}
	dmm.ctx, dmm.cancel = context.WithCancel(ctx)
	if dmm.options == nil {
		dmm.options = NewDBModelOption()
	}
	if dmm.options.databases == nil {
		dmm.options.databases = make(map[string]*DBModelOptionUnit)
	}
	if dmm.modelMap == nil {
		dmm.modelMap = make(map[string][]DBModelMapUnit)
	}
	for _, opt := range opts {
		switch o := opt.(type) {
		case Option:
			o(dmm.options)
		case func(*DBModelOption):
			o(dmm.options)
		}
	}

	return
}

func (dmm *DBModelMap) Register(dbKey string, model iface.IDBModel, initer func(dbMap *gorp.DbMap)) {
	if model == nil {
		return
	}

	dmm.mu.Lock()
	defer dmm.mu.Unlock()

	if dmm.modelMap == nil {
		dmm.modelMap = make(map[string][]DBModelMapUnit)
	}

	mapItems := dmm.modelMap[dbKey]
	for _, mi := range mapItems {
		if mi.model == model {
			return
		}
	}

	dmm.modelMap[dbKey] = append(mapItems, DBModelMapUnit{model: model, initer: initer})
}

func (dmm *DBModelMap) Start() error {
	dmm.mu.RLock()
	keys := make([]string, 0, len(dmm.modelMap))
	for dbKey := range dmm.modelMap {
		keys = append(keys, dbKey)
	}
	dbInfos := make(map[string]DBModelOptionUnit, len(dmm.options.databases))
	for k, v := range dmm.options.databases {
		if v != nil {
			dbInfos[k] = *v
		}
	}
	enableDbTrace := dmm.options.enableDbTrace
	dmm.mu.RUnlock()

	for _, dbKey := range keys {
		dbInfo, ok := dbInfos[dbKey]
		if !ok || dbInfo.uri == "" {
			continue
		}

		if err := dmm.link(dbKey, dbInfo, enableDbTrace); err != nil {
			return err
		}
	}

	return nil
}

func (dmm *DBModelMap) link(dbKey string, dbInfo DBModelOptionUnit, enableDbTrace bool) error {
	db, err := sql.Open("mysql", dbInfo.uri)
	if err != nil {
		return err
	}

	if err = db.Ping(); err != nil {
		_ = db.Close()
		return err
	}

	{
		maxIdle := dbInfo.maxIdle
		if maxIdle <= 0 {
			maxIdle = enums.DB_MAX_IDLE_CONN
		}
		db.SetMaxIdleConns(maxIdle)
	}
	{
		maxOpenCon := dbInfo.maxOpenConn
		if maxOpenCon <= 0 {
			maxOpenCon = enums.DB_MAX_CONN
		}
		db.SetMaxOpenConns(maxOpenCon)
	}
	{
		maxLifetime := dbInfo.conn_max_lifetime
		if maxLifetime <= 0 {
			maxLifetime = enums.DB_CONN_LIFETIME
		}
		db.SetConnMaxLifetime(time.Duration(maxLifetime) * time.Second)
	}

	dbMap := &gorp.DbMap{Db: db, Dialect: gorp.MySQLDialect{Engine: "InnoDB", Encoding: "UTF8"}}
	if enableDbTrace {
		dbMap.TraceOn("[gorp]", &DbLogger{})
	}

	dmm.mu.RLock()
	mapItems := append([]DBModelMapUnit(nil), dmm.modelMap[dbKey]...)
	dmm.mu.RUnlock()
	for _, mi := range mapItems {
		if mi.model == nil {
			continue
		}
		mi.model.SetDbMap(dbMap)
		mi.model.SetDb(db)
		if mi.initer != nil {
			mi.initer(dbMap)
		}
	}

	if dbInfo.ormDefaultDb {
		if err = orm.AddAliasWthDB("default", "mysql", db); err != nil {
			return err
		}
	}

	if dbInfo.tableAutoCheck {
		if err = orm.AddAliasWthDB(dbKey, "mysql", db); err != nil {
			return err
		}
		if err = orm.RunSyncdb(dbKey, false, true); err != nil {
			return err
		}
	}

	return nil
}
