# Mycelium Incubation Lab

Mycelium Incubation Lab 是一个用于演示实验室菌丝培养流程的 Go HTTP 服务。培养技术员登记培养批次，舱室管理员分配培养舱并提交观测，实验负责人推进培养周期并确认是否可以交接。

## 目录

- `cmd/incubation-server`：HTTP 服务入口。
- `internal/domain`：培养批次、培养舱、观测与方案的领域规则。
- `internal/store`：并发安全的进程内状态仓库。
- `internal/service`：跨领域对象的应用流程。
- `internal/worker`：周期推进和稳定观测计算。
- `internal/httpapi`：JSON API 路由与输入输出转换。

## 启动

```bash
go run ./cmd/incubation-server
```

服务默认监听 `127.0.0.1:18163`，可通过 `INCUBATION_ADDR` 覆盖。

## 常用接口

- `GET /health`：服务健康状态。
- `POST /cultures`：登记培养批次，JSON 字段为 `species` 与 `protocol`。
- `POST /cultures/{id}/assign`：分配培养舱，JSON 字段为 `chamber_id`。
- `POST /cultures/{id}/observations`：提交周期观测。
- `POST /cultures/{id}/advance`：推进一个培养周期。
- `GET /cultures/{id}/release`：查询交接摘要。

## 构建与测试

```bash
go build ./...
go test ./...
```

服务不需要数据库或外部环境变量；所有示例培养舱和演示批次会在启动时初始化。
