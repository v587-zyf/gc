# gc

> A self-developed Go framework —— 一套面向游戏 / 后端服务场景的自研 Go 基础框架。

[![Go](https://img.shields.io/badge/Go-1.23%2B-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Module](https://img.shields.io/badge/module-github.com%2Fv587--zyf%2Fgc-2ea44f)](https://github.com/v587-zyf/gc)
[![Go Reference](https://pkg.go.dev/badge/github.com/v587-zyf/gc.svg)](https://pkg.go.dev/github.com/v587-zyf/gc)

`gc` 将服务端开发中高频复用的基础设施收拢在一个仓库内，包括：

- **网络层**：TCP、WebSocket、HTTP（Fiber）、gRPC 服务端 / 客户端与消息队列封装；
- **配置表**：Excel 配置读取、gob 缓存、全局配置解码与字段校验；
- **数据访问**：MySQL（GORM）、MongoDB（qmgo）、Elasticsearch、Redis（单机 / 集群 / 分布式锁）；
- **并发与调度**：字节缓冲池、协程池、异步任务队列、事件派发、有限状态机、模块生命周期管理；
- **基础设施**：Zap 日志、错误码与多语言、API 限流、通用工具函数、Telegram Bot 封装。

各子包可以单独引入，也可以按“模块编排 + 网络层 + 配置表 + 存储 + 日志/错误码”的方式组合成完整服务端进程。

---

## 目录

- [特性一览](#特性一览)
- [技术栈与依赖](#技术栈与依赖)
- [目录结构](#目录结构)
- [环境要求与安装](#环境要求与安装)
- [快速开始](#快速开始)
  - [初始化日志](#初始化日志)
  - [最小 HTTP 服务](#最小-http-服务)
  - [模块编排](#模块编排)
- [网络层 gcnet](#网络层-gcnet)
  - [包总览](#包总览)
  - [HTTP Server](#http-server)
  - [TCP Server / Session / Handler / SessionMgr](#tcp-server--session--handler--sessionmgr)
  - [WebSocket](#websocket)
  - [gRPC](#grpc)
  - [消息帧与网络常量](#消息帧与网络常量)
- [配置表 tabledb](#配置表-tabledb)
  - [设计概览](#设计概览)
  - [Excel 表约定](#excel-表约定)
  - [定义表结构并加载](#定义表结构并加载)
  - [结构体标签](#结构体标签)
  - [复合单元格类型](#复合单元格类型)
  - [全局配置与默认值](#全局配置与默认值)
  - [校验与缓存](#校验与缓存)
- [数据存储](#数据存储)
  - [MySQL](#mysql)
  - [MongoDB](#mongodb)
  - [Elasticsearch](#elasticsearch)
  - [db_model（gorp）](#db_modelgorp)
  - [Redis 与分布式锁](#redis-与分布式锁)
- [并发、任务与状态管理](#并发任务与状态管理)
  - [buffer_pool 缓冲池](#buffer_pool-缓冲池)
  - [worker_pool 协程池](#worker_pool-协程池)
  - [worker_queue 异步任务队列](#worker_queue-异步任务队列)
  - [event 事件派发](#event-事件派发)
  - [state 有限状态机](#state-有限状态机)
  - [module 模块管理器](#module-模块管理器)
- [日志、错误码与中间件](#日志错误码与中间件)
  - [log 日志](#log-日志)
  - [errcode 错误码](#errcode-错误码)
  - [middleware/api_rate_limiter 限流](#middlewareapi_rate_limiter-限流)
- [工具包 utils](#工具包-utils)
- [Telegram Bot 封装](#telegram-bot-封装)
- [示例目录 examples](#示例目录-examples)
- [配置说明](#配置说明)
- [测试与验证](#测试与验证)
- [编码约定与注意事项](#编码约定与注意事项)
- [兼容性与版本](#兼容性与版本)
- [贡献与许可证](#贡献与许可证)

---

## 特性一览

| 领域 | 包路径 | 能力概述 |
| --- | --- | --- |
| HTTP 服务 | `gcnet/http_server` | 基于 Fiber 的服务封装、统一 JSON 响应、Handler 包装与 panic 恢复、HTTPS |
| TCP 服务 | `gcnet/tcp_server`、`tcp_session`、`tcp_session_mgr`、`tcp_handler` | 连接接入、会话读写泵、心跳超时清理、在线会话管理、消息 Handler 注册 |
| WebSocket | `gcnet/ws_server`、`ws_session`、`ws_session_mgr`、`ws_handler` | WebSocket 升级、会话管理、默认路由（`/ws`、`/api/test`、`/api/webHook`）、自定义 HTTP 路由 |
| gRPC | `gcnet/grpc_server`、`grpc_client`、`grpc_msg`、`grpc_server_stream_mgr` | gRPC Server/Client 初始化、keepalive、进程内消息通道、服务端流管理 |
| 配置表 | `tabledb` | Excel 多 Sheet 读取、结构体标签映射、gob 缓存与增量加载、全局配置解码、字段校验 |
| MySQL | `db/mysql` | GORM 封装、泛型 CRUD、乐观锁插件、JSON 数组 / Map 字段类型 |
| MongoDB | `db/mongo` | qmgo 客户端封装、DB / Collection 便捷访问 |
| Elasticsearch | `db/elastic` | olivere/elastic 客户端初始化与健康检查 |
| 旧版 ORM | `db/db_model` | 基于 gorp 的多库注册与启动、基础模型 / 表定义 |
| Redis | `rdb/rdb_single`、`rdb/rdb_cluster` | go-redis 单机 / 集群客户端、基于 SETNX 的分布式锁 |
| 缓冲池 | `buffer_pool` | 字节缓冲对象复用、命中统计、定时清理、默认全局池 |
| 协程池 | `worker_pool` | 固定 / 弹性 worker、任务分发、WS/TCP 任务与延迟发送任务 |
| 任务队列 | `worker_queue` | 异步任务队列封装 |
| 事件 | `event` | 事件监听器上限、`On/Once/Off/Emit`、panic 隔离、按 userID 的 Pool |
| 状态机 | `state` | 有限状态机、触发器切换、Pause/Recover/Stop、可重入回调 |
| 模块管理 | `module` | `IModule` 生命周期管理、并行 Init/Start/Run、逆序 Stop |
| 日志 | `log` | zap + lumberjack、info/error 双输出、按天文件名与轮转 |
| 错误码 | `errcode` | 多语言错误码注册、全局语言切换、回退策略 |
| 限流 | `middleware/api_rate_limiter` | 按 API 维度的令牌桶限流 |
| 工具 | `utils` | 配置、HTTP、时间、随机数、Snowflake、切片/字符串/结构体、并发安全 goroutine 等 |
| Telegram | `telegram/go_tg_bot`、`telegram/tg_bot_api` | 两套 Telegram Bot 库的薄封装 |

---

## 技术栈与依赖

- **Go 版本**：`go.mod` 声明 `go 1.23.0`，`toolchain go1.24.1`。
- **核心第三方库**：
  - HTTP：`github.com/gofiber/fiber/v2`、`github.com/gorilla/mux`
  - WebSocket：`github.com/gorilla/websocket`
  - gRPC / Protobuf：`google.golang.org/grpc`、`google.golang.org/protobuf`
  - MySQL：`gorm.io/gorm`、`gorm.io/driver/mysql`
  - MongoDB：`github.com/qiniu/qmgo`、`go.mongodb.org/mongo-driver`
  - Elasticsearch：`github.com/olivere/elastic/v7`
  - Redis：`github.com/redis/go-redis/v9`
  - Excel：`github.com/tealeg/xlsx`
  - 配置：`github.com/spf13/viper`
  - 日志：`go.uber.org/zap`、`gopkg.in/natefinch/lumberjack.v2`
  - 限流：`golang.org/x/time/rate`
  - 旧版 ORM：`gopkg.in/gorp.v1`、`github.com/astaxie/beego/orm`
  - Telegram：`github.com/PaulSonOfLars/gotgbot/v2`、`github.com/go-telegram-bot-api/telegram-bot-api/v5`

完整依赖与版本见 [`go.mod`](./go.mod)。

---

## 目录结构

```text
gc/
├── buffer_pool/                 # 字节缓冲池（BufferPool / 全局默认池）
├── db/
│   ├── db_model/                # gorp 多数据库模型注册与启动
│   ├── elastic/                 # Elasticsearch 客户端封装
│   ├── mongo/                   # MongoDB（qmgo）封装
│   └── mysql/                   # GORM 封装、泛型 CRUD、乐观锁、JSON 字段类型
├── enums/                       # 网络 / DB / Redis / 语言 / 服务端常量
├── errcode/                     # 错误码与多语言
├── event/                       # 事件派发器与按 userID 的 Pool
├── examples/
│   ├── db/                      # MySQL / MongoDB / db_model 示例
│   ├── elasticsearch/           # ES 增删改查示例
│   ├── protobuf/                # gRPC 服务端 / 客户端示例
│   ├── scene/                   # 网格 AOI 示例
│   └── tdb/                     # Excel 配置表示例（含 excel/ 与 tdb.dat）
├── gcnet/
│   ├── http_server/             # Fiber HTTP 服务封装与中间件
│   ├── tcp_server/              # TCP Server
│   ├── tcp_session/             # TCP 会话（读写泵 / hooks / 心跳）
│   ├── tcp_session_mgr/         # TCP 在线会话管理
│   ├── tcp_handler/             # TCP 消息 Handler 注册
│   ├── ws_server/               # WebSocket / HTTP 服务
│   ├── ws_session/              # WebSocket 会话
│   ├── ws_session_mgr/          # WebSocket 在线会话管理
│   ├── ws_handler/              # WebSocket 消息 Handler 注册
│   ├── grpc_server/             # gRPC Server 封装
│   ├── grpc_client/             # gRPC Client 封装
│   ├── grpc_msg/                # gRPC 进程内消息通道
│   └── grpc_server_stream_mgr/  # 服务端流管理
├── iface/                       # 框架核心接口与消息结构
├── internal/                    # 内部辅助代码
├── log/                         # Zap 日志封装
├── middleware/
│   └── api_rate_limiter/        # API 限流
├── module/                      # 模块管理与默认模块
├── rdb/
│   ├── rdb_single/              # Redis 单机客户端与分布式锁
│   └── rdb_cluster/             # Redis 集群客户端与分布式锁
├── state/                       # 有限状态机
├── tabledb/                     # Excel 配置表加载 / 缓存 / 解码 / 校验
├── telegram/
│   ├── go_tg_bot/               # gotgbot/v2 封装
│   └── tg_bot_api/              # telegram-bot-api/v5 封装
├── utils/                       # 通用工具函数
├── worker_pool/                 # 协程池
├── worker_queue/                # 异步任务队列
├── go.mod / go.sum
└── README.md
```

---

## 环境要求与安装

- Go `1.23` 及以上（`go.mod` 指定 toolchain `go1.24.1`）。
- 使用 MySQL / MongoDB / Elasticsearch / Redis 相关包时，需要本地或远端已启动对应服务。
- 运行 `examples/` 中的部分测试前，请先按示例里的连接串与端口准备依赖服务（详见[示例目录](#示例目录-examples)）。

在已有 Go 模块中使用本仓库：

```bash
go get github.com/v587-zyf/gc
```

克隆源码并在仓库根目录校验：

```bash
git clone https://github.com/v587-zyf/gc.git
cd gc
go build ./...
go test ./...
```

> 说明：仓库内部分测试依赖外部数据库 / ES / Redis 服务，本地未启动对应服务时相关测试可能失败；纯内存包的单元测试可直接运行。

---

## 快速开始

### 初始化日志

```go
package main

import (
	"context"

	"github.com/v587-zyf/gc/log"
	"go.uber.org/zap"
)

func main() {
	ctx := context.Background()

	err := log.Init(ctx,
		log.WithSerName("demo"),
		log.WithSerID(1),
		log.WithLevel(zap.InfoLevel),
	)
	if err != nil {
		panic(err)
	}
	defer log.Close()

	log.Info("service start", zap.String("addr", ":8080"))
	// 输出：info-YYYY-MM-DD.log（默认 ./log 目录），同时输出到 stdout
}
```

### 最小 HTTP 服务

```go
package main

import (
	"context"

	"github.com/v587-zyf/gc/gcnet/http_server"
)

func main() {
	ctx := context.Background()

	if err := http_server.Init(ctx, http_server.WithListenAddr(":8080")); err != nil {
		panic(err)
	}

	http_server.Get("/hello", func(c *http_server.Ctx) (any, error) {
		return map[string]string{"hello": "gc"}, nil
	})

	http_server.Start()
	if err := http_server.Wait(); err != nil {
		panic(err)
	}
}
```

请求 `GET /hello` 时返回统一响应结构：

```json
{
  "code": 0,
  "msg": "ok",
  "success": true,
  "data": {
    "hello": "gc"
  }
}
```

### 模块编排

```go
package main

import (
	"context"

	"github.com/v587-zyf/gc/module"
)

type HelloModule struct {
	module.DefModule
}

func (m *HelloModule) Name() string { return "hello" }
func (m *HelloModule) Start() error { return nil }
func (m *HelloModule) Run()         {}
func (m *HelloModule) Stop()        {}

func main() {
	ctx := context.Background()

	mgr := module.NewModuleMgr()
	mgr.Add(&HelloModule{})

	if err := mgr.Init(ctx); err != nil {
		panic(err)
	}
	if err := mgr.Start(); err != nil {
		panic(err)
	}

	mgr.Run()
	mgr.Stop()
}
```

`ModuleMgr` 会并行执行各模块的 `Init` / `Start` / `Run`，并用 `errors.Join` 汇总前两者的错误；`Stop` 按注册的逆序执行。

---

## 网络层 gcnet

### 包总览

| 子包 | 主要类型 / 入口 | 说明 |
| --- | --- | --- |
| `gcnet/http_server` | `Init`、`Get/Post`、`GetOrigin/PostOrigin`、`SendResponse/SendErrCode/SendError` | Fiber HTTP 服务封装 |
| `gcnet/tcp_server` | `NewTcpServer`、`WithListenAddr`、`WithMethod`、`Start/Stop` | TCP 接入服务 |
| `gcnet/tcp_session` | `NewSession`、`Hooks().OnStart/OnRecv/OnStop/OnMethod`、`SendMsg`、`Heartbeat` | 单连接 TCP 会话 |
| `gcnet/tcp_session_mgr` | `GetSessionMgr`、`RegisterCh/LoginCh/UnRegisterCh`、`Online*`、`Start`、`ClearTimeout` | TCP 全量 / 在线会话管理 |
| `gcnet/tcp_handler` | `Init`、`Register(msgID, handler)`、`GetHandler`、`HasHandler` | TCP 消息处理器注册表 |
| `gcnet/ws_server` | `NewWsServer`、`WithAddr`、`WithMethod`、`WithHandlerFunc`、`Start/Stop` | WebSocket + HTTP 服务 |
| `gcnet/ws_session` | `NewSession`、`Hooks()`、`SendMsg`、`Heartbeat`、`Login` | 单连接 WebSocket 会话 |
| `gcnet/ws_session_mgr` | `GetSessionMgr`、`Online*`、`Start`、`ClearTimeout` | WebSocket 会话管理 |
| `gcnet/ws_handler` | `Init`、`Register(msgID, handler)`、`GetHandler` | WebSocket 消息处理器注册表 |
| `gcnet/grpc_server` | `InitGrpcClient`、`GetServer`、`Start` | gRPC 服务端封装（注意入口函数名为 `InitGrpcClient`） |
| `gcnet/grpc_client` | `InitGrpcClient`、`GetClient`、`Start/Stop` | gRPC 客户端封装 |
| `gcnet/grpc_msg` | `InitGrpcMsg`、`SendToMsg`、`GetMsg`、`WithSize` | 基于 `IProtoMessage` 的进程内消息通道 |
| `gcnet/grpc_server_stream_mgr` | `InitGrpcClientStream`、`Add/Del`、`GetStreamByType`、`RandStreamByType` | 按服务端类型和 ID 管理 gRPC 流 |

### HTTP Server

`gcnet/http_server` 对 Fiber 做了统一响应与错误处理封装。

**统一响应结构**

```go
type Response struct {
	Code    int         `json:"code"`
	Msg     string      `json:"msg"`
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
}
```

- `ResponseHandlerFn`：`func(*Ctx) (any, error)`，成功时自动包装为 `SendResponse`；
- `OriginHandlerFn`：`func(*Ctx) error`，需要自行控制响应；
- `Ctx` 内嵌 `*fiber.Ctx`，可直接使用 Fiber 的请求解析、参数、Header 等能力；
- 包装后的 Handler 会 `recover` panic，记录日志并返回 `ERR_SERVER_INTERNAL`（`code=13`）；
- 返回 `errcode.ErrCode` 时自动输出对应错误码与当前语言描述，其它 error 按 `ERR_STANDARD_ERR` 返回。

**常用方式**

```go
http_server.Init(ctx,
	http_server.WithListenAddr(":8080"),
	// HTTPS：
	// http_server.WithIsHttps(true),
	// http_server.WithPem("server.pem"),
	// http_server.WithKey("server.key"),
)

// 统一 JSON 响应
http_server.Get("/ping", func(c *http_server.Ctx) (any, error) {
	return "pong", nil
})

// 返回业务错误码
http_server.Post("/login", func(c *http_server.Ctx) (any, error) {
	return nil, errcode.ERR_PARAM
})

// 原始响应（自行写入 body / status）
http_server.GetOrigin("/raw", func(c *http_server.Ctx) error {
	return c.SendString("raw ok")
})

// 中间件：统一处理 errcode
// import hsMiddleware "github.com/v587-zyf/gc/gcnet/http_server/middleware"
http_server.Use(hsMiddleware.NewErrHandler())

http_server.Start()
err := http_server.Wait()
```

**服务端实例与默认实例**

- 包级函数 `Init / Start / Stop / Wait / Get / Post / GetOrigin / PostOrigin / Use / UseOrigin / GetApp / GetHttpServer` 操作包级默认实例；
- 也可以使用 `NewHttpServer()` 返回独立 `*HttpServer`，调用其 `Init / Start / Stop / Wait / GetApp / Get / Post / ...` 方法；
- 默认 Fiber 配置为：`ReadTimeout=5s`、`WriteTimeout=10s`、`IdleTimeout=90s`、`DisableStartupMessage=true`、`JSONEncoder/JSONDecoder` 使用标准库。

### TCP Server / Session / Handler / SessionMgr

#### 服务端接入

```go
type MyTcpMethod struct{}

func (m *MyTcpMethod) Name() string { return "my_tcp" }
func (m *MyTcpMethod) Start(ss iface.ITcpSession) {
	// 连接建立
}
func (m *MyTcpMethod) Recv(ss iface.ITcpSession, data any) {
	// 收到原始字节数据（详见下方“帧与分包说明”）
}
func (m *MyTcpMethod) Stop(ss iface.ITcpSession) {
	// 连接关闭
}

func startTCP(ctx context.Context) error {
	s := tcp_server.NewTcpServer()
	if err := s.Init(ctx,
		tcp_server.WithListenAddr(":9000"),
		tcp_server.WithMethod(&MyTcpMethod{}),
	); err != nil {
		return err
	}
	go s.Start() // Start 内部会调用 Wait 阻塞，按需放入 goroutine
	return nil
}
```

包级 `tcp_server.Init(ctx, opts...)` 设置默认实例，随后 `Start()` / `Stop()` 操作默认实例。

#### 会话生命周期

- `tcp_server.Start()` 启动 `tcp_session_mgr.GetSessionMgr().Start()`，并在 accept 循环中：
  1. `tcp_session.NewSession(ctx, conn)` 创建会话；
  2. `ss.Hooks().OnMethod(method)` 注册生命周期回调；
  3. 向 `RegisterCh` 投递会话；
  4. `ss.Start()` 启动读泵与写泵（`readPump` / `IOPump`）。
- `Hooks` 支持 `OnStart`、`OnRecv`、`OnStop` 添加多个回调，也可通过 `OnMethod` 一次注册实现 `iface.ITcpSessionMethod` 的对象；
- 会话缓存：`Set/Get/Remove`；
- 心跳：`Heartbeat()` 刷新最近心跳时间，`IsHeartbeatTimeout(now)` 以 `enums.HEARTBEAT_TIMEOUT`（30s）判定超时；
- 登录：`Login()` 将当前会话投递到 `LoginCh`，由 `SessionMgr` 以会话 `GetID()` 作为在线 key；
- 发送：`SendMsg(fn func(args ...any) ([]byte, error), args ...any) error`。`fn` 生成待发送字节并投递到长度为 1024 的 `outChan`；队列满或会话已关闭返回 `ERR_NET_SEND_TIMEOUT`；
- `IOPump` 写失败时最多重试 3 次，退避时间按 100ms × 2^attempt 递增；`Close()` 幂等，并通过 `UnRegisterCh` 通知管理器移除；
- `IConn` / `ITcpSession` / `IWsSession` 等接口定义在 `iface` 包。

#### SessionMgr

`tcp_session_mgr.GetSessionMgr()` 提供：

- 通道：`RegisterCh`、`LoginCh`、`UnRegisterCh`（容量均为 512）；
- 全量连接：`AllAdd / AllDel / AllLength / GetAll / AllRange / IsConn`；
- 在线会话：`OnlineAdd / OnlineDel / OnlineGetOne / IsOnline / OnlineRange / OnlineLen`；
- `Start()`：启动通道消费循环与超时清理；`ClearTimeout()` 按心跳超时关闭并移除会话；
- `Disconnect` 仅在当前在线会话等于传入会话时才删除，避免错删新登录会话。

#### TcpHandler

`gcnet/tcp_handler` 是消息 ID 到处理函数的注册表：

```go
tcp_handler.Init(ctx, tcp_handler.WithName("logic"))
tcp_handler.Register(1001, func(ss iface.ITcpSession, data any) {
	// 处理消息
})
if tcp_handler.HasHandler(1001) {
	fn := tcp_handler.GetHandler(1001)
	_ = fn
}
```

也提供 `NewTcpHandler()` 独立实例与 `WithStartFn / WithRecvFn / WithStopFn` 选项，实现与 `ITcpSessionMethod` 一致的回调结构。`ws_handler` 对应 WebSocket 版本（`msgID uint32` + `ws_session.Recv`）。

### WebSocket

`gcnet/ws_server` 基于 `net/http` 与 `gorilla/websocket`：

```go
s := ws_server.NewWsServer()
if err := s.Init(ctx,
	ws_server.WithAddr(":8081"),
	ws_server.WithMethod(&MyWsMethod{}), // 实现 iface.IWsSessionMethod
	ws_server.WithHandlerFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}, "GET"),
); err != nil {
	panic(err)
}
go s.Start()
```

- 默认路由（未通过 `WithWsFunc` 传入自定义 `http.Handler` 时）：
  - `GET /api/test`：直接返回 200；
  - `POST /api/webHook`：将请求体解析为 `gotgbot.Update` 并交给 `go_tg_bot.ProcessUpdate`；
  - `GET /ws`：升级为 WebSocket 连接。
- `WithHandlerFunc` 只有在使用默认 `mux.Router` 时才会被追加，传入自定义 `WithWsFunc` 时不会追加；
- 升级完成后创建 `ws_session.NewSession(ctx, wsConn)`，把客户端 IP 写入会话键 `"ip"`，投递到 `RegisterCh` 并启动会话；
- `ws_session.Session` 通过 `gorilla/websocket` 读取消息（`ReadMessage`），消息超过 `enums.MAX_MSG_SIZE`（1MB）会被丢弃；发送使用二进制帧（`websocket.BinaryMessage`），写失败重试 3 次；
- `Hooks` 提供 `OnStart / OnRecv / OnStop / OnMethod`；`Heartbeat()`、`Login()`、`SendMsg` 语义与 TCP 会话一致；
- `ws_session_mgr` 与 `tcp_session_mgr` 同构：三通道 + 全量 / 在线映射 + `Start` / `ClearTimeout`；`ws_server.Start()` 会启动该管理器；
- `WithHttps(true)` + `WithPem` + `WithKey` 可启用 TLS，`Stop()` 使用 5s 超时优雅关闭 HTTP Server。

### gRPC

**服务端**

```go
s := grpc_server.NewGrpcServer()
if err := s.Init(ctx, grpc_server.WithListenAddr(":50051")); err != nil {
	panic(err)
}
// 注册业务服务，例如：
// pb.RegisterHelloServiceServer(s.GetServer(), &Server{})
go s.Start()
```

- 也可使用包级 `grpc_server.InitGrpcClient(ctx, grpc_server.WithListenAddr(addr))`（函数名历史原因如此）与 `GetServer()/Get()/Start()`；
- 服务端默认 keepalive：`EnforcementPolicy.MinTime=30s`、允许无流；`ServerParameters.Time=30s`、`Timeout=20s`。

**客户端**

```go
if err := grpc_client.InitGrpcClient(ctx,
	grpc_client.WithListenAddr(":50051"),
); err != nil {
	panic(err)
}
defer grpc_client.Stop()

conn := grpc_client.GetClient()
_ = conn
```

- 连接地址使用 `passthrough:<addr>`，传输凭证为 `insecure.NewCredentials()`（明文，不适用于公网不可信网络）；
- 客户端 keepalive：`Time=30s`、`Timeout=20s`、`PermitWithoutStream=true`；
- `NewGrpcClient()` 可使用独立实例。

**进程内消息通道 `grpc_msg`**

```go
_ = grpc_msg.InitGrpcMsg(ctx, grpc_msg.WithSize(1024))
grpc_msg.SendToMsg(msg) // msg 需实现 iface.IProtoMessage（即 proto.Message）
for m := range grpc_msg.GetMsg() {
	_ = m
}
```

默认队列容量为 `1024 * 5`（5120）；`SendToMsg` 在上下文取消时退出阻塞。

**服务端流管理 `grpc_server_stream_mgr`**

```go
_ = grpc_server_stream_mgr.InitGrpcClientStream()
mgr := grpc_server_stream_mgr.Get()
mgr.Add(serverType, userID, stream)
defer mgr.Del(serverType, userID)

snapshot := mgr.GetStreamByType(serverType) // 返回副本
one := mgr.RandStreamByType(serverType)      // 返回任意一条或 nil
_ = snapshot
_ = one
```

### 消息帧与网络常量

`iface.MessageFrame` 定义如下：

```go
type MessageFrame struct {
	Len    uint32
	MsgID  uint16
	Tag    uint32
	UserID uint64
	Body   IProtoMessage
}
```

字段头长度合计 `4 + 2 + 4 + 8 = 18` 字节，对应 `enums.MSG_HEADER_SIZE = 18`。

`gcnet/tcp_session/session.go` 中的私有 `split` 方法按如下约定识别帧边界：

1. 前 4 字节按**小端** `uint32` 解析为 body 长度 `n`；
2. 整包长度为 `n + MSG_HEADER_SIZE`；
3. 数据不足时等待更多字节。

常见网络常量（`enums/core.go`）：

| 常量 | 值 | 说明 |
| --- | --- | --- |
| `MSG_HEADER_SIZE` | `18` | 帧头字节数 |
| `MSG_MAX_PACKET_SIZE` | `65535 * 5` | 单包长度上限 |
| `MAX_MSG_SIZE` | `1024 * 1024` | 最大消息长度（WebSocket 读取校验使用） |
| `READ_BUFF_SIZE_INIT` | `8 * 1024` | 读缓冲初始大小 |
| `READ_BUFF_SIZE_MAX` | `64 * 1024 * 10` | 读缓冲最大大小 |
| `WRITE_BUFF_SIZE_INIT` | `16 * 1024` | 写缓冲初始大小 |
| `CONN_WRITE_WAIT_TIME` | `10s` | 写超时 |
| `HEARTBEAT_INTERVAL` | `10s` | 心跳间隔约定 |
| `HEARTBEAT_TIMEOUT` | `30s` | 心跳超时判定 |
| `CONN_READ_LIMIT` | `1024` | 连接读取限制 |
| `CONN_READ_DEADLINE` | `60s` | 读取截止时间约定 |

> **重要说明（以源码为准）**
>
> - 当前 `tcp_session` 的 `readPump` 将每次 `conn.Read` 得到的**原始字节块**直接通过 `Hooks.OnRecv` 交给上层，**没有自动调用 `split` 进行拆包**；`split` 目前仅作为私有辅助函数存在。
> - 仓库内**没有**导出通用的帧打包 / 解包 API；`MessageFrame` 只是结构约定，`Body` 为 Protobuf 消息。
> - `tcp_session` 写失败日志中读取前 2 字节 `msgID` 使用的是 `binary.BigEndian`，与 `split` 的小端长度字段属于不同位置、不同语义，实际业务实现编解码时请明确自洽的字节序与字段布局。
> - 因此，基于 TCP 的业务协议需要在 `Recv` / 会话回调中自行完成粘包拆包与编解码。

---

## 配置表 tabledb

### 设计概览

`tabledb` 负责将 Excel（`.xlsx`）配置表加载为 Go 结构体，并把解析结果缓存为 gob 文件 `tdb.dat`。典型目录结构：

```text
tdb/
├── tdb.dat          # gob 缓存（首次加载后生成）
└── excel/
    ├── globals.xlsx
    ├── chapter.xlsx
    └── item.xlsx
```

核心类型：

```go
type TableDb struct {
	TableDbPath string
	Ver         string
	FileModTime map[string]int64
	FileInfos   []FileInfo
	InitConf    any
}

type FileInfo struct {
	FileName   string
	SheetInfos []SheetInfo
}

type SheetInfo struct {
	SheetName   string
	Initer      func(iface.ITableDb, []any) error
	ObjPropType any
}

type GlobalBaseCfg struct {
	Id    int    `col:"id" client:"id"`
	Type  string `col:"clientType" client:"clientType"`
	Name  string `col:"name" client:"name"`
	Value string `col:"value" client:"value"`
}
```

`iface.ITableDb` 定义了配置表对象需要实现的接口：

```go
type ITableDb interface {
	Init(path string)
	Patch()
	Load(tdb ITableDb) error
	GetConf() any
	CheckConf(c any) error
}
```

### Excel 表约定

`TableDb.loadFile` 调用 `ReadXlsxSheet(sheet, objType, 0, 2, nil)`，对应以下约定：

- **表头行**：第 0 行（Excel 第 1 行）的单元格文本为列名，通过结构体 `col` 标签匹配；
- **头部区域**：第 0~3 行（前 4 行）不产生数据，常用于列名、类型、说明等；
- **数据起始行**：第 4 行（Excel 第 5 行）开始为数据行；
- **首列**：第 0 列（A 列）被跳过，数据从第 1 列（B 列）开始读取；当某行的首个读取列为空时结束读取，后续若再出现非空行会报“空行”错误；
- **类型转换**：
  - `bool`：支持 `1/0` 及 `strconv.ParseBool` 可解析值；
  - 整数：按浮点解析后四舍五入为整数（`utils.RoundFloat(..., 0)`）；
  - 浮点：`strconv.ParseFloat`；
  - 字符串：移除换行符并转义双引号；
- **缺失列检查**：结构体上所有非空 `col` 标签必须能在表头中找到，否则返回错误；
- 若字段类型实现了 `Decoder`（`Decode(str string) error`），优先调用其 `Decode`，不会走内置整数 / 浮点解析；
- `client` 标签用于标记需导出给客户端的字段；框架会统计这些字段的文本大小，但不在此包内生成客户端文件；
- `groupFinder` 参数可用于按分组动态计算整数字段值，正常 `Load` 路径传入 `nil`。

### 定义表结构并加载

推荐参照 `examples/tdb` 组织：

```go
package tdb

import (
	"encoding/gob"

	"github.com/v587-zyf/gc/iface"
	"github.com/v587-zyf/gc/tabledb"
)

type TableBase struct {
	ChapterCfgs map[int]*ChapterCfg
	ItemCfgs    map[int]*ItemCfg
}

type ChapterCfg struct {
	Id     int  `col:"id" client:"id"`
	Locked bool `col:"locked" client:"locked"`
}

type ItemCfg struct {
	Id    int    `col:"id" client:"id"`
	Name  string `col:"name" client:"name"`
}

type InitConf struct {
	StrengthMax int     `conf:"strength_max" default:"240"`
	OreExtra    float64 `conf:"ore_extra" default:"6.25"`
}

type Tdb struct {
	*tabledb.TableDb
	*TableBase
}

var tdb *Tdb

func init() {
	tdb = &Tdb{
		TableBase: &TableBase{},
		TableDb: &tabledb.TableDb{
			FileModTime: make(map[string]int64),
			InitConf:    &InitConf{},
		},
	}
}

func Init(path string) error {
	tdb.TableDb.FileInfos = []tabledb.FileInfo{
		{
			FileName: "globals.xlsx",
			SheetInfos: []tabledb.SheetInfo{
				{SheetName: "global", Initer: tabledb.LoadGlobalConf, ObjPropType: tabledb.GlobalBaseCfg{}},
			},
		},
		{
			FileName: "chapter.xlsx",
			SheetInfos: []tabledb.SheetInfo{
				{SheetName: "chapter", Initer: tabledb.MapLoader("ChapterCfgs", "Id"), ObjPropType: ChapterCfg{}},
			},
		},
		{
			FileName: "item.xlsx",
			SheetInfos: []tabledb.SheetInfo{
				{SheetName: "item", Initer: tabledb.MapLoader("ItemCfgs", "Id"), ObjPropType: ItemCfg{}},
			},
		},
	}

	// gob 缓存要求所有被编码的具体类型已注册
	gob.Register(tabledb.GlobalBaseCfg{})
	gob.Register(InitConf{})
	gob.Register(ChapterCfg{})
	gob.Register(ItemCfg{})

	tdb.Init(path)
	if err := tdb.Load(tdb); err != nil {
		return err
	}
	// 可在加载完成后执行额外校验或补丁
	return tdb.CheckConf(tdb.InitConf)
}

func Conf() *InitConf {
	if c, ok := tdb.InitConf.(InitConf); ok {
		return &c
	}
	return tdb.InitConf.(*InitConf)
}

func GetItem(id int) *ItemCfg { return tdb.ItemCfgs[id] }
```

要点：

- `SheetInfo.ObjPropType` 必须是**结构体值**（不能传指针，否则 `Load` 报错）；
- `SheetInfo.Initer` 不能为空；常用 `MapLoader` 和 `LoadGlobalConf`；
- 使用目录模式时，`Load` 会：
  1. 若存在 `tdb.dat` 则先用 gob 解码；
  2. 扫描 `excel/` 下各文件修改时间，只重新加载发生变化的文件（并发执行，内部用 `utils.GoSafe` 保护）；
  3. 若发生变更则重新生成 `tdb.dat` 并更新 `Ver`；
  4. 调用 `Patch()` 与 `Check()`；
- 如果 `TableDbPath` 指向单个 `.dat` 文件，则只执行 gob 解码；
- `MapLoader(fieldName, keyFieldName)` 通过反射把 sheet 每行对象放入 `TableBase` 的指定 map 字段，key 取对象上的 `keyFieldName` 字段；重复 key 会返回错误；
- `LoadGlobalConf` 要求 sheet 行对象为 `*GlobalBaseCfg` 且 `Name` 不重复，然后将 `Name → Value` 解码到 `tableDb.GetConf()` 指向的配置结构体。

### 结构体标签

| 标签 | 作用 | 示例 |
| --- | --- | --- |
| `col:"列名"` | 映射 Excel 表头列名 | ``Id int `col:"id"` `` |
| `client:"字段名"` | 标记客户端导出字段（并参与字段文本大小统计） | ``Name string `col:"name" client:"name"` `` |
| `conf:"配置名"` | 全局配置项名称（对应 `globals.xlsx` 的 `name`） | ``StrengthMax int `conf:"strength_max"` `` |
| `default:"值"` | 全局配置缺失或为空时的默认值 | ``OreExtra float64 `conf:"ore_extra" default:"6.25"` `` |
| `checker:"名称_参数"` | 字段校验标签，名称按下划线拆分，首段小写后查内置校验器 | ``A int `col:"a" checker:"condition"` `` |

> **校验现状说明**：`tabledb/checker.go` 当前内置的 `condition` 校验函数为占位实现（直接返回 `true`）。`CheckIter` 接口中的 `check()` 方法未导出，包外类型无法直接实现；如需业务级引用完整性校验，建议在配置表封装层（如 `Init` / `Patch` 中）显式编写，或在包内扩展 checker。`CheckConf(obj)` 可用于对指定结构体做反射式检查，但不要依赖当前 `condition` 占位校验产生实际拦截效果。

### 复合单元格类型

`tabledb` 内置以下实现 `Decoder` 的复合类型，可直接作为结构体字段类型：

| 类型 | Go 定义 | 文本格式示例 | 说明 |
| --- | --- | --- | --- |
| `IntSlice` | `[]int` | `1\|2\|3` | 提供 `String(sep)`、`ToInt32Slice()` |
| `FloatSlice` | `[]float64` | `1.5\|2.5` | 以 `\|` 分隔 |
| `StringSlice` | `[]string` | `a\|b\|c` | 空白字符串解码为空切片 |
| `IntSlice2` | `[][]int` | `1,2\|3,4` | 行内 `,`，行间 `\|` |
| `StringSlice2` | `[][]string` | `a,b;c,d` | 行内 `,`，行间 `;` |
| `IntMap` | `map[int]int` | `1,10\|2,20` | 重复 key 报错；提供 `Add`、`Clone` |
| `HmsTime` | `Hour/Minute/Second` | `1:2:3` | 校验时分秒范围；提供 `GetSecondsFromZero()`、`String()` |
| `HmsTimes` | `[]*HmsTime` | `1:2:3\|4:5:6` | 多个时间点，`\|` 分隔 |

实现自定义解码类型：

```go
type MyValue struct{ V int }

func (m *MyValue) Decode(str string) error {
	// 自定义解析逻辑
	return nil
}
```

只要字段指针实现 `Decode(string) error`，`ReadXlsxSheet` 与 `DecodeConfValues` 都会优先使用它。

### 全局配置与默认值

`globals.xlsx` 的 `global` Sheet 每行对应一个 `GlobalBaseCfg`，约定列名为 `id`、`clientType`、`name`、`value`。`LoadGlobalConf` 将 `value` 按 `conf` 标签写入 `InitConf`：

```go
type InitConf struct {
	StrengthMax int            `conf:"strength_max" default:"240"`
	OreExtra    float64        `conf:"ore_extra" default:"6.25"`
	Enable      bool           `conf:"enable" default:"true"`
	Items       tabledb.IntSlice `conf:"items" default:"1|2|3"`
}
```

- 目标必须是**非空结构体指针**；
- 配置项为空时使用 `default` 标签值；
- 支持基本类型（`bool`、整数、无符号整数、浮点、字符串等）以及实现了 `Decoder` 的字段；
- 也可单独调用 `tabledb.DecodeConfValues(confPtr, map[string]*GlobalBaseCfg)` 进行解码。

### 校验与缓存

- `Check()` 会反射遍历 `TableBase` 中的 map 字段并对每个配置对象执行检查；
- 配置表目录模式下，只有文件修改时间变化才会重新解析对应 Excel，未变化的表直接复用 `tdb.dat` 中的 gob 数据，加快启动；
- 新增 / 修改配置结构体后，务必同步执行 `gob.Register(...)`，否则 `tdb.dat` 生成或读取时会因类型未注册而失败；
- 删除 `tdb.dat` 可强制全量重建缓存；
- 目录模式下 `Load` 会调用 `Patch()` 与 `Check()`，业务层同时可在自身 `Load` 外围追加自定义 `CheckConf` 逻辑。

---

## 数据存储

### MySQL

`db/mysql` 基于 GORM，提供包级默认实例与独立实例。

```go
import (
	"context"

	"github.com/v587-zyf/gc/db/mysql"
)

func initMySQL() error {
	return mysql.Init(context.Background(),
		mysql.WithUri("root:root@tcp(127.0.0.1:3306)/test?charset=utf8mb4&parseTime=true"),
		mysql.WithMaxConn(20),             // 默认 enums.DB_MAX_CONN = 5
		mysql.WithMaxIdleConn(5),          // 默认 enums.DB_MAX_IDLE_CONN = 2
		mysql.WithConnMaxLifetime(60),     // 秒；默认 enums.DB_CONN_LIFETIME = 10
	)
}
```

- 包级函数：`Init`、`GetDB() *gorm.DB`、`GetCtx()`、`AddAutoCreateDb(db any)`、`AutoCreateDbs() error`；
- 独立实例：`NewMysql()`，方法 `Init / GetDB / GetCtx / AddAutoCreateDb / AutoCreateDbs`；
- 初始化时自动 `Use(&OptimisticLocker{})`，并 `Ping` 校验连接；
- `AddAutoCreateDb` + `AutoCreateDbs` 等价于把模型加入 `AutoMigrate` 列表；
- 默认 GORM Logger 级别为 `Silent`，迁移时禁用外键约束。

**泛型 CRUD**

```go
type User struct {
	ID      uint `gorm:"primaryKey"`
	Name    string
	Version int
}

func demo(db *gorm.DB) error {
	u := &User{Name: "alice"}

	if err := mysql.CreateModel(u, nil); err != nil { return err }
	if err := mysql.LoadModel(u); err != nil { return err }
	if err := mysql.SaveModel(u, nil); err != nil { return err }
	if err := mysql.UpdateModel(u, nil); err != nil { return err }
	if err := mysql.UpdateWhereModel(u); err != nil { return err }
	if err := mysql.SoftDeleteModel(u, nil); err != nil { return err }
	if err := mysql.MustDeleteModel(u, nil); err != nil { return err }

	list := []User{}
	if err := mysql.CreateManyModel(&list, nil); err != nil { return err }
	return nil
}
```

函数签名与行为：

| 函数 | 说明 |
| --- | --- |
| `SaveModel[T](m *T, txDB *gorm.DB) error` | `db.Save(m)`，需要主键 |
| `UpdateModel[T](m *T, txDB *gorm.DB) error` | `db.Updates(m)`，需要主键 |
| `UpdateWhereModel[T](m *T) error` | `db.Model(m).Updates(m)`，用模型字段作条件 |
| `CreateModel[T](m *T, txDB *gorm.DB) error` | `db.Create(m)` |
| `CreateManyModel[T](m *[]T, txDB *gorm.DB) error` | 批量创建 |
| `LoadModel[T](m *T) error` | `db.First(m)`，记录不存在返回 `"record not found"` |
| `SoftDeleteModel[T](m *T, txDB *gorm.DB) error` | `db.Delete(m)` |
| `MustDeleteModel[T](m *T, txDB *gorm.DB) error` | `db.Unscoped().Delete(m)` 物理删除 |

`txDB` 为 `nil` 时使用 `mysql.GetDB()`；`UpdateWhereModel` 与 `LoadModel` 不接受 `txDB`。所有错误都带有 `failed to ...` 包装前缀。

**乐观锁插件 `OptimisticLocker`**

- 在更新前查找模型中名为 `Version` 的 `int` 字段，将其自增，并添加 `version = 旧值` 的 `WHERE` 条件；
- 更新后若 `RowsAffected == 0`，返回 `optimistic lock error: no rows were updated, indicating a concurrent modification`；
- 模型没有 `Version` 字段时更新会报 `optimistic lock error: no Version field found`。因此使用默认实例执行 `Updates` / `Save` 的更新模型必须包含 `Version int`。

**JSON 字段类型**

```go
type Profile struct {
	Tags  mysql.Array[string]  `gorm:"type:json"`
	Attrs mysql.Map[string, int] `gorm:"type:json"`
}
```

`Array[T]` 与 `Map[K, V]` 实现 `sql.Scanner` / `driver.Valuer`：读写 JSON 文本，`nil` 或空集合写入 `NULL`。

### MongoDB

`db/mongo` 基于 `github.com/qiniu/qmgo`：

```go
if err := mongo.Init(ctx,
	mongo.WithUri("mongodb://127.0.0.1:27017"),
	mongo.WithDb("game"),
); err != nil {
	panic(err)
}

col := mongo.Collection("players") // 默认库下的集合
other := mongo.DB("other_db")      // 指定库
client := mongo.Get().Get()
_ = col
_ = other
_ = client
```

- 包级函数：`Init(ctx, opts...)`、`Get() *Mongo`、`DB(dbName) *qmgo.Database`、`Collection(colName) *qmgo.Collection`；
- 独立实例：`NewMongo()`，`Init / Close / Get / GetDB / GetCtx / DB / Collection`；
- `Init` 会创建客户端并 `Ping(10)`，失败时关闭连接并返回错误；
- 未初始化时包级 `Get()` 返回 `nil`，`DB` / `Collection` 做了 nil 防护。

### Elasticsearch

`db/elastic` 基于 `github.com/olivere/elastic/v7`：

```go
if err := elastic.Init(ctx,
	elastic.WithHost("127.0.0.1"),
	elastic.WithPort(9200),
	elastic.WithHttps(false),
	// elastic.WithUserName("elastic"),
	// elastic.WithPassword("secret"),
); err != nil {
	panic(err)
}

client := elastic.Get()
_ = client
```

- 包级函数：`Init(ctx, opts...)`、`Get() *elastic.Client`、`GetCtx()`；
- 独立实例：`NewElastic()`；
- 连接 URL 由 `http(s)://host:port` 拼接，开启 gzip，健康检查间隔 10s，禁用 sniff；
- 仅当用户名和密码都非空时启用 BasicAuth，初始化后执行 `Ping` 健康检查。

### db_model（gorp）

`db/db_model` 是早期的 gorp / Beego ORM 数据访问封装：

- 提供 `DBBaseModel`（`DbMap() *gorp.DbMap`、`Db() *sql.DB`、`SetDbMap`、`SetDb`）、`BaseTable`（默认表名 `defName` 与表引擎 / 编码 / 注释 / 索引约定）、`DbLogger`；
- 包级与实例 API：`Init(ctx, opts...)`、`Register(dbKey, model, initer)`、`Start() error`；
- 模型通过 `Register` 注册到指定 `dbKey`，启动时按库建立 `gorp.DbMap` 并把 `DbMap`/`Db` 注入模型，再执行 `initer`；
- `WithEnableDbTrace(true)` 可开启 SQL Trace 输出到 `log`；
- **使用限制**：`WithDatabase(dbName, *DBModelOptionUnit)` 需要传入 `DBModelOptionUnit`，但其连接字段（`uri`、连接池参数等）目前均未导出，包外调用者无法通过公开 API 配置连接串。新项目建议直接使用 `db/mysql`；`db_model` 主要保留给历史代码或后续完善。

### Redis 与分布式锁

提供单机与集群两套同构封装：

```go
// 单机
if err := rdb_single.InitSingle(ctx,
	rdb_single.WithAddr("127.0.0.1:6379"),
	rdb_single.WithUsername(""),
	rdb_single.WithPwd(""),
); err != nil {
	panic(err)
}
client := rdb_single.Get()       // *redis.Client
_ = rdb_single.GetCtx()

// 集群
if err := rdb_cluster.InitCluster(ctx,
	rdb_cluster.WithAddr([]string{"127.0.0.1:7000", "127.0.0.1:7001"}),
	rdb_cluster.WithUsername(""),
	rdb_cluster.WithPwd(""),
); err != nil {
	panic(err)
}
clusterClient := rdb_cluster.Get() // *redis.ClusterClient
_ = clusterClient
```

- 单机客户端默认 `DB=0`、`PoolSize=300`；初始化时执行 `Ping`；
- 独立实例：`NewRedisSingle()` / `NewRedisCluster()`；
- 包级 `Get`、`GetCtx`、`GetLocker`、`UnLocks` 在未初始化时做了 nil 防护。

**分布式锁**

```go
locker := rdb_single.GetLocker("sid-1", "user:1001")
if locker == nil {
	// 加锁失败（15s 内重试 10 次，每次间隔 200ms）
	return
}
defer locker.Unlock()

// 使用 locker.Get() *redis.Client、locker.GetCtx() 操作同一 Redis
```

实现要点：

- `GetLocker(token, keys)` 生成实际 Redis key 为 `{lock}` + `keys`，value 为 `token + "::" + Unix 秒时间戳`；
- 通过 `SETNX` 加锁，TTL 15 秒；最多尝试 10 次，每次间隔 200ms，上下文取消则提前返回；
- `GetLocker` 失败返回 `nil`；
- `Locker.Unlock()` 调用内部 `UnLocks`：读取锁值，若 `token` 前缀相等，或当前时间已超过锁时间 + 15 秒，则 `DEL` 释放；否则视为无权释放；
- 包级 `UnLocks(sid, keys)` 直接操作传入的 key，不会自动拼接 `{lock}` 前缀，需与写入的 key 保持一致；使用 `GetLocker` 时优先通过 `Locker.Unlock()` 释放；
- 该锁是轻量级非严格所有权锁（15 秒后可被抢占释放），不能替代需要严格 fencing token 的分布式一致性方案。

---

## 并发、任务与状态管理

### buffer_pool 缓冲池

用于复用 `*Buffer`（`Buffer{Data []byte}`），减少高频分配。

```go
if err := buffer_pool.Init(ctx,
	buffer_pool.WithSize(100),                  // 预分配数量，默认 100
	buffer_pool.WithBufferSize(1024),           // 每个 buffer 容量，默认 1024
	buffer_pool.WithMaxSize(100),               // 池容量上限，默认 100
	buffer_pool.WithAutoCleanup(true),          // 是否定时清理，默认 true
	buffer_pool.WithCleanupPeriod(time.Second), // 清理周期，默认 1s
); err != nil {
	panic(err)
}

buf := buffer_pool.GetBuffer()
if buf != nil {
	// 使用 buf.Data
	buffer_pool.Put(buf)
}
stats := buffer_pool.GetStats()
_ = stats
```

- 包级 API：`Init(ctx, opts...)`、`GetCtx()`、`GetBufferPool()`、`GetBuffer() *Buffer`、`Put(buf *Buffer)`、`GetStats() map[string]int`；
- 独立实例：`NewBufferPool()`，方法 `Init / Get / Put / GetStats / Close / GetCtx`；
- 未显式 `Init` 时，包级函数会懒加载一个默认池；
- 池已关闭或上下文取消时 `Get()` 返回 `nil`；`Put(nil)` 安全；归还时会把 `Data` 截断为长度 0；
- `GetStats` 返回统计副本（命中 / 未命中等计数）。

### worker_pool 协程池

```go
err := worker_pool.Init(ctx,
	worker_pool.WithMaxCount(64*1024), // 默认 256*1024
	worker_pool.WithMinCount(16),      // 默认 10
	worker_pool.WithErrHandler(func(args ...any) {
		// 任务 panic 回调
	}),
)
if err != nil {
	panic(err)
}

// 自定义任务：实现 iface.ITask { Do() }
// worker_pool.Assign(task)

// 把网络会话任务交给协程池
// worker_pool.AssignWsTask(fn, wsSession, data)
// worker_pool.AssignTcpTask(fn, tcpSession, data)
// worker_pool.AssignDelayTask(time.Second, fn, wsSession, data)
```

- 默认 `maxWorkerCnt=256*1024`、`minWorkerCnt=10`、空闲清理时间 `idleCleanTime=5m`；
- 包级 `Init` 会创建默认池、初始化并调用 `Start()`；使用 `NewWorkerPool()` 时需自行 `Init` + `Start` + `Stop`；
- `Assign(task)` 在池停止 / 上下文取消时返回错误，worker 数量达到上限时返回 `ERR_WP_TOO_MANY_WORKER`；
- worker 执行任务时对 panic 做 recover，保证 worker 可继续消费；
- 提供 `AssignWsTask(fn ws_session.Recv, ss iface.IWsSession, data any)`、`AssignTcpTask(fn tcp_session.Recv, ss iface.ITcpSession, data any)`、`AssignDelaySendTask(delay, fn, ss, data)`；包级延迟接口为 `AssignDelayTask`，签名同上（仅 WS 会话版本）。

### worker_queue 异步任务队列

```go
if err := worker_queue.Init(ctx, worker_queue.WithMaxCount(128)); err != nil {
	panic(err)
}

worker_queue.Push(func() {
	// 异步执行
})
```

- 独立实例：`NewWorkerQueue()`，默认最大并发 `256`，`Init(ctx, WithMaxCount(n), WithErrHandler(fn))`；
- `Push(job)` 把任务放入双端队列；当前并发未达上限时启动消费 goroutine，并发执行直到队列为空；
- 任务 panic 时调用错误处理回调，否则记录 `log.Error`；
- 上下文取消后 `Push` 直接丢弃任务；
- `WorkerQueue.Pending()` 返回当前排队数量（用于监控 / 测试）。

### event 事件派发

```go
em := event.NewEventEmitter(100) // maxListeners <= 0 时使用默认 100

var onLogin event.ListenerFn = func(args ...any) {
	userID := args[0].(int)
	_ = userID
}

if err := em.On("login", onLogin); err != nil {
	panic(err)
}
em.Once("login", func(args ...any) {
	// 只触发一次
})
if err := em.Emit("login", 1001); err != nil {
	panic(err)
}
if err := em.Off("login", onLogin); err != nil {
	panic(err)
}
```

- `ListenerFn` 为 `func(...any)`；
- `On / Once` 有监听器数量上限，超过返回 `ERR_EVENT_LISTENER_LIMIT`；
- `Off(eventName, fn)` 按注册时传入的原始函数匹配；对同代码指针的闭包会结合函数值指针精确区分，无法唯一匹配时返回 `ERR_EVENT_LISTENER_NOT_FIND`；
- `Emit` 在没有监听器时返回 `ERR_EVENT_LISTENER_EMPTY`；依次调用监听器并逐个 recover panic，单个监听器异常不影响其他监听器；
- `GenListener(fn)` 可将普通有类型函数适配为 `ListenerFn`，调用时自动校验参数个数与类型（可转换时做类型转换，不匹配则静默跳过）；
- `event.Pool` 按 `userID int32` 管理独立 `EventEmitter`：
  - `pool := event.NewPool()`
  - `em, created := pool.Get(1001)`
  - `pool.Remove(1001)`。

### state 有限状态机

```go
type IdleState struct{ state.DefaultState }
type RunState struct{ state.DefaultState }

func (s *IdleState) Enter()   {}
func (s *IdleState) Execute() {}
func (s *IdleState) End()     {}
func (s *RunState) Execute()  {}

const triggerStart iface.StateTrigger = 1

fsm := state.NewFsm()
idle := &IdleState{}
run := &RunState{}

fsm.Register(triggerStart, []iface.IState{idle}, run)
fsm.Start(idle) // 调用 idle.Enter()

fsm.Run() // 顺序调用当前状态的 ExecuteBefore / Execute / ExecuteAfter
if err := fsm.Event(triggerStart); err != nil {
	// 切换失败：未启动或没有匹配的转移
}

fsm.Pause()
fsm.Recover()
fsm.SetSleepTime(1000) // 1000ms 内 Run 不执行
fsm.Stop()             // 停止并调用当前状态 End()
```

- `iface.IState`：`Enter / ExecuteBefore / Execute / ExecuteAfter / End`；`state.DefaultState` 提供全部空实现，可嵌入按需覆写；
- 转移通过 `Register(trigger, fromStates, toState)` 注册，同一 `trigger` 可为不同源状态指定不同目标状态；
- `Event(trigger)`：先 `prev.End()`，再切换到目标状态并 `Enter()`；回调执行时不持锁，可在回调内安全重入 FSM；若 `End()` 中又切换了状态，则不会对旧目标状态重复 `Enter()`；
- `Start(initState)` 置 `isRun=true` 并调用 `Enter`；`Run()` 不自带循环，需要外部定时或每帧调用；
- `SetInitState` 可在启动前设置初始状态但不调用 `Enter`；
- `Debug()` 输出当前运行与状态信息到日志。

### module 模块管理器

- `iface.IModule`：`Name() string`、`Init(ctx, opts ...iface.Option) error`、`Start() error`、`Run()`、`Stop()`；
- `module.DefModule` 提供默认空实现与 `GetCtx()`；
- `module.NewModuleMgr()` 创建管理器：
  - `Add(m)`：`nil` 或重名会直接 `panic`（fail-fast）；
  - `Get(name)`、`Del(name)`、`Length()`；
  - `Init(ctx, opts...) error`：并行调用所有模块 `Init`，汇总错误；无模块时返回 `no module`；
  - `Start() error`：并行调用所有模块 `Start`，汇总错误；无模块时返回 `no module`；
  - `Run()`：并行调用所有模块 `Run` 并等待全部返回；
  - `Stop()`：按注册的**逆序**同步调用 `Stop`，单个模块 panic 会被 recover 并记录日志，不影响其余模块。

---

## 日志、错误码与中间件

### log 日志

`log` 基于 `zap` + `lumberjack`，同时支持控制台与文件输出，info / error 分流。

```go
err := log.Init(ctx,
	log.WithSerName("game-server"),
	log.WithSerID(1),
	log.WithLevel(zap.DebugLevel),
	log.WithIsStdout(true),
	log.WithIsStackTrace(true),
	log.WithSkipCaller(3),
	log.WithInfoPath("./log"),
	log.WithInfoMaxSize(100), // MB
	log.WithInfoMaxAge(90),   // 天
	log.WithErrPath("./log"),
	log.WithErrMaxSize(100),
	log.WithErrMaxAge(90),
)
if err != nil {
	panic(err)
}
defer log.Close()

log.Info("server started", zap.Int("pid", 1))
log.Warn("slow request", zap.Duration("cost", 0))
log.Error("request failed", zap.String("path", "/login"))

logger := log.With(zap.String("module", "rank"))
logger.Debug("rank refreshed")
```

- 默认值：级别 `Debug`、输出 stdout `true`、堆栈 `true`、`skipCaller=3`、info / error 路径均为 `./log`、单文件最大 100MB、保留 90 天、最大备份 999；
- 文件名模板：`%s/info-%d-%d-%d.log` 与 `%s/error-%d-%d-%d.log`（按天轮转）；error 级别会写入 error 文件；
- `WithSerName` / `WithSerID` 设置后会自动附加服务名字段；
- 包级函数：`Info / Debug / Warn / Error`、`With(fields...) *Logger`、`GetDefaultLogger()`、`Close()`；
- `Init` 之前直接调用包级日志函数也可安全工作（使用默认日志器）；`Close()` 幂等。

### errcode 错误码

```go
errcode.SetLanguage(enums.LANG_CN) // 默认 enums.LANG_EN

var ERR_MY_CODE = errcode.CreateErrCode(10001,
	errcode.NewCodeLang("参数无效", enums.LANG_CN),
	errcode.NewCodeLang("invalid parameter", enums.LANG_EN),
)

err := error(ERR_MY_CODE)
fmt.Println(err.Error())          // 当前语言描述
fmt.Println(ERR_MY_CODE.Int())    // 10001
fmt.Println(ERR_MY_CODE.Int32())
fmt.Println(ERR_MY_CODE.UInt32())
```

- `ErrCode` 底层为 `int32`，实现 `error`；可直接作为 `error` 返回并配合 `errors.As` 提取；
- `CreateErrCode(code, args...)`：同一 code 可注册多语言；同一 code 同一语言重复注册会 `panic`，无语言参数也会 `panic`；
- `Error()` 回退顺序：当前语言 → 英文 → 任意已有语言 → `UNKNOW_ERR_CODE[%d]`；
- 内置错误码分组：
  - `0` 成功、`1` 通用失败、`2` 验签失败、`3` 参数错误、`4` 配置为空；
  - `11~16` 网络发送超时、包长度限制、服务器内部错误、工作池任务过多、JSON 打包 / 解包错误；
  - `31~34` 事件相关错误；
  - `51~59` MQ 相关错误；
  - `101~106` 用户 / Redis / Mongo 相关错误。

### middleware/api_rate_limiter 限流

基于 `golang.org/x/time/rate`，按 API 字符串维度懒创建令牌桶：

```go
if err := api_rate_limiter.Init(ctx,
	api_rate_limiter.WithRateLimit(100), // 每秒 100 个
	api_rate_limiter.WithBurst(200),     // 突发 200
); err != nil {
	panic(err)
}

if !api_rate_limiter.LimitCheck("/api/login") {
	// 触发限流
}
```

- 包级 `Init / LimitCheck` 操作默认实例；使用前必须先 `Init` 并设置速率与突发容量（选项默认值为零值）；
- 独立实例：`limiter := api_rate_limiter.NewAPIRateLimiter()`，调用 `Init(ctx, opts...)`，再用 `limiter.LimitCheck(api)` 或 `limiter.GetLimiter(api)` 获取 `*rate.Limiter`；
- 每个不同的 `api` 字符串拥有独立 limiter，首次访问时通过 `sync.Map.LoadOrStore` 创建。

---

## 工具包 utils

`utils` 提供项目日常开发常用辅助函数，按主题归类如下（均为 `package utils` 导出函数）：

| 分类 | 主要函数 |
| --- | --- |
| 配置 | `LoadConf(fileName, rawVal)`、`Load(configVal, path, fileName...)`：viper 读取配置文件后，按结构体 `env` 标签用环境变量覆盖字段 |
| 文件 | `WriteFile`、`AppendFile`、`WriteJSONFile` |
| HTTP | `HttpGet`、`HttpPost`、`PostForm`、`PostJson`、`PostJsonDiyClient(urls, data, caAddr)` |
| 数据库辅助 | `GetAllFieldsAsString(obj)`、`GetAllFieldsAsStringWithTableName(obj, tableName)` |
| 深拷贝 | `Copy(src)`、`Iface(v)` |
| 并发安全 | `GoSafe(fnName, fn)`、`GoSafeWithCallback(fnName, fn, onPanic)`、`WaitExit()` |
| 定时 | `NewTimeWork()`：`Start(id int32, fn func(), interval time.Duration)`、`Reset(id, interval)`、`Stop(id)`、`Close()` |
| ID | `NewUint32IdAllocator(seq)`、`GenerateSessionId()`、`NewSnowflake(node int64) (*Snowflake, error)`、`ID` 与 `ParseInt64 / ParseUint64 / ParseString / ParseBase2` |
| 随机 | `RandWeightByMap`、`RandSeq`、`NewFastRand(seed)`、`RandomString` 类型（预置 `AlphabetNumeric` / `Numeric`，方法 `Generate(n)`、`Intn`、`Uint32`、`Uint64`）、`RandomWithAll / RandomWithMin / RandomWithMax / RandomWithNo` |
| 数值 | `MinInt`、`MaxInt`、`CeilFloat64`、`RoundFloat`、`RoundUp`、`FnvNumber[T]`、`FnvString`、`Float64ToUint64`、`BinaryPow`、`IsSameSlice[T]` |
| 时间 | `GetNowUTC`、`GetYesterdayUTC`、`GetYearMonthDay`、`GetYearWeek`、`GetYearMonth`、`IsToday`、`IsLastDayOfMonth`、`GetZeroTime`、`GetZeroTimeInt64`、`GetDateInt`、`GetHourDiffer` 等 |
| 切片 / Map | `IntSlice`、`Float64Slice`、`StringSlice`、`IntMap` 及字符串互转、类型转换、去重、Join、`InCollection`、`GetIntersectionElem`、`Split` |
| 字符串 | `MD5`、`GUID`、`Token`、`StrToInt / StrToInt32 / StrToInt64 / StrToUInt32 / StrToUInt64 / StrToFloat`、`Int32ArrayToString`、`StringToInt32Array`、`UnicodeEmojiCode/UnicodeEmojiDecode`、`TrimSpace` |
| 反射 / 通用 | `IsZero`、`ToBinaryNumber`、`MethodExists`、`MaskXOR`、`BufferReset`、`WithDefault`、`SelectValue` |
| 网络 | `GetLocalIp`、`GetIpAddress`、`GetHttpIP`、`IsIPv6`、`GetAddrFromURL` |
| URL | `UrlParamParse`、`UrlParamCheckExist`、`UrlParamSort` |
| Telegram | `TgGetHmacSha256`、`TgCheck(initData, loginToken)`，用于校验 Telegram WebApp initData |
| 其它 | `GetFunctionName`、`GetFunNameByCaller`、`StructToValuesByKey`、`ValidateColumn` |

示例：

```go
if err := utils.Load(&cfg, "./conf/config.yml"); err != nil {
	panic(err)
}

utils.GoSafe("background job", func() {
	// 内部 panic 会记录日志而不会拖垮进程
})

id, err := utils.NewSnowflake(1)
if err == nil {
	_ = id
}

n := utils.RandWeightByMap(map[int]int{1: 10, 2: 90})
_ = n
```

### 配置加载补充

- `utils.LoadConf(fileName, &cfg)` 用 viper 按扩展名解析文件并 `Unmarshal`；文件名缺少扩展名会返回错误；
- `utils.Load(&cfg, path, fileName...)`：`fileName` 非空时直接把 `fileName[0]` 当作配置文件路径；未传或为空时使用 `path` 作为配置文件路径，`path` 也为空则默认 `./conf/config.yml`；
- 若环境变量 `MODE` 非空，未显式指定文件名时会在扩展名前插入 `.<MODE>`（如 `config.yml` → `config.prod.yml`）；
- 结构体**顶层字段**可加 `env:"ENV_NAME"`，`Load` 在读取配置文件后使用环境变量覆盖字符串、整数、无符号整数、布尔与浮点字段；环境变量为空或解析失败则跳过；嵌套结构体字段不参与环境变量覆盖；
- 若目标不是非空结构体指针，`Load` 在文件读取后直接返回 `nil`，不做环境变量覆盖。

---

## Telegram Bot 封装

仓库提供两套库的薄封装：

1. `telegram/go_tg_bot`（基于 `github.com/PaulSonOfLars/gotgbot/v2`）：
   - `InitTgBot(ctx, WithToken(token), WithWebHookHost(host), WithWebHookDir(dir))`
   - `AddHandle(handler ext.Handler)`、`Start()`、`StartWebHook()`、`ProcessUpdate(*gotgbot.Update)`
   - `ws_server` 默认的 `POST /api/webHook` 会把请求体解析为 `gotgbot.Update` 并调用 `go_tg_bot.ProcessUpdate`。
2. `telegram/tg_bot_api`（基于 `github.com/go-telegram-bot-api/telegram-bot-api/v5`）：
   - `InitTgBot(ctx, WithToken(token))` 等包级入口。

```go
_ = go_tg_bot.InitTgBot(ctx,
	go_tg_bot.WithToken("BOT_TOKEN"),
)
// go_tg_bot.AddHandle(...)
// go_tg_bot.Start()
```

> Webhook 模式需要与 `ws_server`（或你自己的 HTTP 服务）配合，将 Telegram 回调转发给 `ProcessUpdate`；不要把 Bot Token 提交到仓库。

---

## 示例目录 examples

| 路径 | 内容 | 运行依赖 |
| --- | --- | --- |
| `examples/db/mysql` | GORM 插入 / 查询模型示例 | 本地 MySQL（`root:root@tcp(127.0.0.1)/test`） |
| `examples/db/mongo` | qmgo 使用与计数器示例 | 本地 MongoDB |
| `examples/db/db_model` | gorp 注册、建表、自增 ID 分配示例 | 本地 MySQL |
| `examples/elasticsearch` | `Create / Delete / Get / Index / Query / Search / Update` 示例 | 本地 Elasticsearch `127.0.0.1:9200` |
| `examples/protobuf` | gRPC `HelloService` 服务端 / 客户端以及生成代码 `out/` | 无需外部服务，占用 `:50051` |
| `examples/scene` | `AOIManager` 网格 AOI 与 `Point` 格子对象示例 | 纯内存 |
| `examples/tdb` | Excel 配置表示例，含 `excel/*.xlsx`、`tdb.dat`、`tdb_test.go` | 读取本地 `excel/` 目录 |

说明：

- `examples/` 中的测试多数会直接连接上述默认端口与默认账号，运行前请确认服务可用或自行修改连接串；
- `examples/tdb` 是 `tabledb` 最完整的接入范例，展示了 `globals.xlsx`、`chapter.xlsx`、`item.xlsx` 三个 Sheet 的 `FileInfo` 定义、`MapLoader` / `LoadGlobalConf`、gob 注册以及全局配置 `InitConf` 的 `conf/default` 标签用法；
- 修改 `examples/tdb/excel/*.xlsx` 后，`TableDb.Load` 会依据修改时间重新加载并刷新 `tdb.dat`。

---

## 配置说明

- 框架本身不包含版本化的全局配置文件，各存储 / 服务组件均通过选项函数在代码中配置；
- `utils.Load` / `utils.LoadConf` 可用于加载业务配置文件（YAML / JSON 等 viper 支持的格式）；
- 未显式指定文件名时，配置文件路径默认为 `./conf/config.yml`，并可通过环境变量 `MODE` 选择带模式后缀的配置（如 `MODE=prod` → `config.prod.yml`）；
- 通过顶层结构体字段的 `env` 标签支持环境变量覆盖，适合容器化部署。

示例：

```yaml
# ./conf/config.yml
server_addr: ":8080"
mysql_uri: "root:root@tcp(127.0.0.1:3306)/game?charset=utf8mb4&parseTime=true"
```

```go
type Config struct {
	ServerAddr string `mapstructure:"server_addr" env:"GC_SERVER_ADDR"`
	MySQLUri   string `mapstructure:"mysql_uri" env:"GC_MYSQL_URI"`
}

var cfg Config
if err := utils.Load(&cfg, "./conf/config.yml"); err != nil {
	panic(err)
}
// GC_MYSQL_URI 环境变量可覆盖 cfg.MySQLUri
```

嵌套配置示例（注意嵌套字段不支持 `env` 覆盖）：

```go
type NestedConfig struct {
	Server struct {
		Addr string `mapstructure:"addr"`
	} `mapstructure:"server"`
	MySQL struct {
		Uri string `mapstructure:"uri"`
	} `mapstructure:"mysql"`
}
```

---

## 测试与验证

```bash
# 编译全部包与示例
go build ./...

# 运行全部测试（部分测试依赖本地 MySQL / MongoDB / ES / Redis）
go test ./...

# 仅运行不依赖外部服务的包
go test ./buffer_pool ./event ./state ./module ./errcode ./worker_pool ./tabledb ./utils ...
```

- 各包包含单元测试（如 `buffer_pool`、`event`、`state`、`module`、`errcode`、`tabledb`、`utils`、`gcnet/*`、`worker_pool` 等）；
- `db/*`、`examples/db/*`、`examples/elasticsearch` 等测试会连接本地服务，未启动服务时失败属于环境依赖问题；
- 提交改动前建议至少执行 `gofmt`、`go vet ./...` 与对应包的 `go test ./包路径`。

---

## 编码约定与注意事项

1. **默认实例模式**：大量包提供包级 `Init` 设置默认实例，再通过包级函数或 `Get()` 访问；多实例场景使用 `NewXxx()` 独立对象。
2. **Context 优先**：初始化、网络、存储组件均接收 `context.Context`，上下文取消时后台 goroutine 与阻塞操作会退出（各包实现略有差异）。
3. **初始化顺序**：日志（可选但推荐）→ 配置表 → 存储 / Redis → 网络服务 → 模块管理器；`log` / `errcode` / `event` 等基础包不依赖其它业务组件初始化。
4. **TCP 不自动拆包**：`tcp_session` 回调收到的是原始字节块，业务层需自行实现帧头读写与粘包处理；`MessageFrame` 仅给出 18 字节头字段顺序与长度约定。
5. **gRPC 默认明文**：`grpc_client` 使用 `insecure.NewCredentials()`，生产环境公网通信需自行替换为 TLS 凭证。
6. **MySQL 乐观锁**：默认实例启用 `OptimisticLocker` 后，所有更新模型都需要 `Version int` 字段。
7. **Redis 分布式锁**：锁 TTL 为 15 秒，获取失败返回 `nil`，释放为“持有者匹配或超时后可释放”的宽松策略，按业务一致性要求评估是否适用。
8. **tabledb 校验**：内置 `condition` checker 目前是占位实现；缓存依赖 `gob.Register`，新增配置类型必须注册。
9. **db_model 限制**：`DBModelOptionUnit` 字段未导出，外部包无法通过公开 API 填充数据库连接配置，新项目优先使用 `db/mysql`。
10. **错误处理**：`GoSafe` / HTTP 包装器 / event / worker / module 均做了 panic recover，但 panic 仍会记录日志，不应作为常规控制流使用。
11. **配置表并发**：`tabledb` 加载多个 Excel 时并发执行，但写入结果由各 `Initer` 决定，业务层若需更强并发保障请在加载完成后统一对外提供服务。

---

## 兼容性与版本

- **模块路径**：`github.com/v587-zyf/gc`
- **Go 版本**：最低 `1.23.0`，推荐使用 `go1.24.1` toolchain
- 仓库未声明固定语义化版本标签；请通过 `go.mod` 锁定 commit 或使用 `go get github.com/v587-zyf/gc@<commit>` 固定版本；
- 主要依赖升级时请关注：
  - Fiber v2、GORM、go-redis v9、MongoDB driver、Elasticsearch v7、gRPC 的兼容变化；
  - `tabledb` 依赖 `tealeg/xlsx v1.0.5` 的 API；
  - `db_model` 依赖 `gorp.v1` 与 Beego ORM。

---

## 贡献与许可证

### 贡献

欢迎提交 Issue 与 Pull Request：

1. Fork 仓库并从主分支创建功能分支；
2. 保持改动聚焦，遵循现有代码风格（`gofmt`、清晰的包内注释）；
3. 新增 / 修改行为时补充对应单元测试；
4. 提交前运行 `go build ./...`、`go vet ./...` 及相关包测试；
5. 在 PR 描述中说明改动目的、影响范围与验证方式。

### 许可证

本仓库当前**未包含 `LICENSE` 文件**，因此默认保留所有权利。如需在商业或开源项目中使用，请先联系仓库作者确认授权方式。

- 作者联系邮箱（来自原 README）：`1322816443@qq.com`
- 项目地址：<https://github.com/v587-zyf/gc>

