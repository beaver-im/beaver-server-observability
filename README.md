# beaver-server-observability

日志与可观测性**增值服务**独立仓。核心仓 `beaver-server` 保持低配闭环：`beaverlog` 只写本地 logx/stdout，不接 MQ、不接 OpenSearch。

本仓做两件事：**服务端运行日志的采集与检索**、**客户端日志的上报与落库**。
“统计/埋点聚合”能力已删除（原 `track` 统计语义、`im-platform-logs` topic、日志 MQ consumer 全部移除），只保留日志本身。

## 边界

| 能力 | 归属 | 说明 |
|---|---|---|
| 服务端日志采集 | Docker 侧 Vector | 采集容器 stdout 打 `source=server` 写 `beaver-logs`，业务进程不感知 |
| 客户端日志上报 | 本仓 `observability_api` | 公开面 `log_public`，SDK 批量上报后按白名单裁剪写 `beaver-logs`，`source` 用客户端自报值 |
| 日志检索 | 本仓 `observability_api` | 机器面查 `beaver-logs` 单索引，`source` 可选过滤 |
| 统计/埋点聚合 | 已删除 | 无 `im-platform-logs`、无 MQ consumer、无聚合指标字段 |
| 核心仓日志 | `beaver-server/utils/beaverlog` | 仅本地输出；核心仓不声明日志 topic、不依赖 OpenSearch |

## 进程与端口

| 进程 | 端口 | 配置 |
|---|---|---|
| `observability_api` | 22800 | `app/observability/observability_api/etc/observability.yaml` |
| Vector | 无业务端口 | `docker/vector/vector.yaml` |

两条入口，互不混用：

- **东西向机器面**：`beaver-backend` 按 `RemoteProxy.observability` 的内网地址直连查日志，不经网关。
- **北向公开面**：客户端日志上报经 `gateway_api` 转发。网关按 etcd 找 `observability_api`，因此本进程**注册 etcd**（仅为服务发现），且 group 段以 `_public` 结尾由网关 `PublicPatterns` 通用放行，不需要 `ServiceAlias`/`AuthRules` 特例。

## HTTP 契约

契约文件：`app/observability/observability_api/observability_api.api`（入口）→ `api/log.api`、`api/log_public.api`、`api/machine.api`。
统一六段路径 `/{team}/{surface}/{service}/{group}/v1/{action}`：

| 方法 | 路径 | 鉴权 | 用途 |
|---|---|---|---|
| POST | `/beaver-observability/api/observability/machine/v1/token` | clientId/clientSecret | 换机器票，受众 `observability:internal` |
| POST | `/beaver-observability/api/observability/log/v1/query_logs` | 机器票（JwtS2s） | 查 `beaver-logs`，`source` 可选过滤（server/main/render/flutter…） |
| POST | `/beaver-observability/api/observability/log_public/v1/report` | 公开（网关放行） | 客户端日志上报，`source` 用客户端自报值 |

机器面统一 go-zero 信封 `{code,msg,result}` + lowerCamel 字段。

调用方：`beaver-server-backend/remote/observability` → `machine/v1/token` + `log/v1/query_logs`，凭据在 backend yaml 的 `RemoteProxy.observability`。

## 索引与字段

**只有一个索引 `beaver-logs`**，服务端与客户端日志同桶，靠 `source` 区分。同桶是为了能按 `traceId` / `user_id` 把两端日志串起来排查；要分开看时查询传 `source` 即可。

| 写入方 | `source` | 字段 |
|---|---|---|
| Docker 侧 Vector | `server`（Vector 打标） | `@timestamp`、`level`、`content`/`message`、`module`、`scene`、`caller`、`user_id`、`device_id`、`traceId` |
| 本仓 `log_public` | 客户端自报：`main`/`render`（桌面）、`flutter`（移动端），缺失兜底 `client` | `@timestamp`、`level`、`message`、`module`、`source`、`user_id`、`device_id`、`platform`、`project_name`、`version`、`timestamp` |

公开面上报**按白名单裁剪字段**（见 `logic/log_public/reportlogslogic.go` 的 `clientLogFields`）：任意客户端塞随机键会撑爆 OpenSearch mapping，因此未知键一律丢弃；`source` 在白名单内且**采用客户端自报值**，服务端只做小写归一与长度收敛（≤32），缺失时才兜底 `client`——服务端日志由 Vector 打 `server`，不经过本接口，无需防伪造；单次上限 `coreopensearch.BulkMaxDocs`（500 条）。

## 失败语义

- 核心仓 `beaverlog` 没有 MQ sink：服务端错误只写本地，绝不回灌日志 topic。
- 日志采集的重试/缓冲/背压全部在 Vector 侧，业务进程不感知日志库是否可用。
- 上报接口单条脏数据只丢自己，不拖垮整批；部分失败按已写入条数返回，客户端不重试。
- 查询 API 只读，不写任何存储；OpenSearch 不可用时直接返回错误，不重试放大。
- OpenSearch 连续失败 5 次熔断 30s，避免持续拨号耗尽本地端口。

## 生成

```bash
cd app/observability/observability_api
goctl api validate --api observability_api.api
goctl api go --api observability_api.api --dir . --home ../../../template
```

生成后需把 `internal/logic/<group>/*.go` 的包名统一为 `logic`（模板已固化），handler 才能直接 `logic.New…`。

## 部署

`deploy/docker-compose.yaml` 包含 `observability_api` 与 `vector`，配置在 `deploy/*.yaml`。
