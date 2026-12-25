package elastic

import (
	"testing"
)

func TestElasticNilSafe(t *testing.T) {
	if Get() != nil || GetCtx() != nil {
		t.Fatal("package funcs should be nil-safe before Init")
	}
}

func TestElasticOptions(t *testing.T) {
	o := NewElasticOption()
	WithHttps(true)(o)
	WithHost("h")(o)
	WithPort(9200)(o)
	WithUserName("u")(o)
	WithPassword("p")(o)
	if !o.https || o.host != "h" || o.port != 9200 || o.userName != "u" || o.password != "p" {
		t.Fatalf("options=%+v", o)
	}
}

func TestElasticInitInvalidHost(t *testing.T) {
	e := NewElastic()
	// 含空格的主机名无法解析 URL，应快速失败
	if err := e.Init(nil, WithHost("bad host"), WithPort(9200), func(o *ElasticOption) {}); err == nil {
		t.Fatal("expected error for invalid host")
	}
}
