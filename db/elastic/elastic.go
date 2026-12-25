package elastic

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/olivere/elastic/v7"
)

type Elastic struct {
	options *ElasticOption

	client *elastic.Client

	ctx    context.Context
	cancel context.CancelFunc
}

func NewElastic() *Elastic {
	m := &Elastic{
		options: NewMysqlOption(),
	}

	return m
}

func (e *Elastic) Init(ctx context.Context, opts ...any) (err error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if e.cancel != nil {
		e.cancel()
	}
	e.ctx, e.cancel = context.WithCancel(ctx)
	for _, opt := range opts {
		switch o := opt.(type) {
		case Option:
			o(e.options)
		case func(*ElasticOption):
			o(e.options)
		}
	}

	var linkUrl string
	if e.options.https {
		linkUrl = fmt.Sprintf("https://%s:%d", e.options.host, e.options.port)
	} else {
		linkUrl = fmt.Sprintf("http://%s:%d", e.options.host, e.options.port)
	}
	esopts := []elastic.ClientOptionFunc{
		// elasticsearch 地址，多个地址使用逗号分隔
		elastic.SetURL(linkUrl),
		// 开启gzip压缩
		elastic.SetGzip(true),
		// 设置健康检查间隔
		elastic.SetHealthcheckInterval(10 * time.Second),
		// 设置错误日志输出
		elastic.SetErrorLog(log.New(os.Stderr, "ELASTIC ", log.LstdFlags)),
		// 设置info日志输出
		elastic.SetInfoLog(log.New(os.Stdout, "", log.LstdFlags)),
		// 禁用集群嗅探
		elastic.SetSniff(false),
	}
	if e.options.userName != "" && e.options.password != "" {
		esopts = append(esopts, elastic.SetBasicAuth(e.options.userName, e.options.password))
	}
	e.client, err = elastic.NewClient(esopts...)
	if err != nil {
		fmt.Printf("elastic connection error: %v\n", err)
		return
	}

	// 使用配置的节点地址做健康检查
	_, _, err = e.client.Ping(linkUrl).Do(e.ctx)
	if err != nil {
		log.Printf("elastic connection error: %v\n", err)
		return
	}
	return
}

func (e *Elastic) Get() *elastic.Client {
	return e.client
}
func (e *Elastic) GetCtx() context.Context {
	return e.ctx
}
