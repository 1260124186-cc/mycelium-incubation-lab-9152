# 修复前故障复现（Docker）

## 项目与标准命令

- 验证日期：2026 年 8 月 24 日
- 验证平台：Docker Desktop，`linux/arm64`
- 构建命令：`docker build --progress=plain -f benzhi.Dockerfile -t go-mycelium-010-bug:20260824 .`
- 服务命令：`docker run --rm --name mycelium-010 -d -p 18163:18163 go-mycelium-010-bug:20260824 sh -c 'go run ./cmd/incubation-server'`

## 环境构建与编译

容器内实际构建通过：

```text
go version go1.26.2 linux/arm64
go build ./...
```

## 故障触发步骤

服务就绪后，先查看演示培养批次的交接摘要；补录首条正常观测后再次查看：

```bash
curl -i http://127.0.0.1:18163/cultures/demo-culture/release

curl -i -X POST http://127.0.0.1:18163/cultures/demo-culture/observations \
  -H 'Content-Type: application/json' \
  -d '{"cycle":1,"coverage":78,"moisture":"balanced","note":"normal observation"}'

curl -i http://127.0.0.1:18163/cultures/demo-culture/release
```

## 实际错误输出

```text
initial release response:
HTTP/1.1 503 Service Unavailable
Content-Type: application/json
Date: Mon, 24 Aug 2026 01:47:42 GMT
Content-Length: 97

{"status":"handoff_pending","error":"handoff evidence is not prepared for culture demo-culture"}


observation response:
HTTP/1.1 200 OK
Content-Type: application/json
Date: Mon, 24 Aug 2026 01:47:42 GMT
Content-Length: 562

{"status":"observation_recorded","data":{"id":"demo-culture","species":"oyster","protocol":{"name":"fast","target_cycles":2,"minimum_coverage":62,"stable_observations":1,"minimum_temperature":21,"maximum_temperature":26,"minimum_humidity":68,"maximum_humidity":90},"state":"incubating","chamber_id":"chamber-a","current_cycle":0,"observations":[{"culture_id":"demo-culture","cycle":1,"coverage":78,"moisture":"balanced","note":"normal observation"}],"stable_streak":1,"created_at":"2026-08-24T01:47:42.283223805Z","updated_at":"2026-08-24T01:47:42.304390388Z"}}


release after evidence response:
HTTP/1.1 500 Internal Server Error
Content-Type: application/json
Date: Mon, 24 Aug 2026 01:47:42 GMT
Content-Length: 92

{"status":"error","error":"handoff preparation is already active for culture demo-culture"}
```

## 期望行为

首次查看尚未具备观测证据的批次应返回等待提示；补录有效观测后，新的摘要请求应根据当前培养状态正常响应，而不应持续报处理中。
