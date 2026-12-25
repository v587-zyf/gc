package elastic

import (
	"context"

	"github.com/olivere/elastic/v7"
)

var defElastic *Elastic

func Init(ctx context.Context, opts ...any) (err error) {
	defElastic = NewElastic()
	if err = defElastic.Init(ctx, opts...); err != nil {
		return err
	}

	return nil
}

func Get() *elastic.Client {
	if defElastic == nil {
		return nil
	}
	return defElastic.Get()
}
func GetCtx() context.Context {
	if defElastic == nil {
		return nil
	}
	return defElastic.GetCtx()
}
