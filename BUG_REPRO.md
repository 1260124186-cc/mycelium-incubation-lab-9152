# 修复前故障复现（Docker）

## 项目与标准命令

- 验证日期：2026 年 8 月 24 日
- 验证平台：Docker Desktop，`linux/arm64`
- 构建命令：`docker build --progress=plain -f benzhi.Dockerfile -t go-mycelium-009-bug:20260824 .`
- 服务命令：`docker run --rm --name mycelium-009 -d -p 18163:18163 go-mycelium-009-bug:20260824 sh -c 'go run ./cmd/incubation-server'`

## 环境构建与编译

容器内实际构建通过：

```text
go version go1.26.2 linux/arm64
go build ./...
```

## 故障触发步骤

服务就绪后，向演示培养批次提交一条带有审计复核标记的首条观测；接口失败后，再以相同周期补录一条正常观测：

```bash
curl -i -X POST http://127.0.0.1:18163/cultures/demo-culture/observations \
  -H 'Content-Type: application/json' \
  -d '{"cycle":1,"coverage":78,"moisture":"balanced","note":"operator retry"}'

curl -i -X POST http://127.0.0.1:18163/cultures/demo-culture/observations \
  -H 'Content-Type: application/json' \
  -d '{"cycle":1,"coverage":78,"moisture":"balanced","note":"operator retry confirmed"}'

curl -i http://127.0.0.1:18163/cultures/demo-culture/report
```

## 实际错误输出

```text
first observation response:
HTTP/1.1 500 Internal Server Error
Content-Type: application/json
Date: Mon, 24 Aug 2026 01:46:52 GMT
Content-Length: 113

{"status":"error","error":"audit journal rejected observation: balanced at 78 percent coverage; operator retry"}


normal retry response:
HTTP/1.1 409 Conflict
Content-Type: application/json
Date: Mon, 24 Aug 2026 01:46:52 GMT
Content-Length: 77

{"status":"conflict","error":"an observation already exists for this cycle"}


report response:
HTTP/1.1 200 OK
Content-Type: application/json
Date: Mon, 24 Aug 2026 01:46:52 GMT
Content-Length: 1364

{"status":"culture_report","data":{"culture_id":"demo-culture","event_count":2,"release_path":"/cultures/demo-culture/release","report":{"culture":{"id":"demo-culture","species":"oyster","protocol":{"name":"fast","target_cycles":2,"minimum_coverage":62,"stable_observations":1,"minimum_temperature":21,"maximum_temperature":26,"minimum_humidity":68,"maximum_humidity":90},"state":"incubating","chamber_id":"chamber-a","current_cycle":0,"observations":[{"culture_id":"demo-culture","cycle":1,"coverage":78,"moisture":"balanced","note":"operator retry"}],"stable_streak":1,"created_at":"2026-08-24T01:46:52.622195587Z","updated_at":"2026-08-24T01:46:52.673795337Z"},"display_state":"incubating","trend":"insufficient","observation_window":{"start_cycle":1,"end_cycle":1,"stable":true,"coverage":{"minimum":78,"maximum":78,"average":78,"latest":78,"samples":1},"moisture":{"dry":0,"balanced":1,"wet":0,"dominant":"balanced"}},"readiness":{"assigned":true,"target_cycles_met":false,"stable_evidence_met":true,"coverage_met":true,"complete":false,"missing":["complete target cycles"]},"events":{"total":2,"lifecycle":2,"latest":"chamber_assigned","types":["chamber_assigned","culture_registered"]},"latest_event":{"culture_id":"demo-culture","type":"chamber_assigned","detail":"chamber assigned","at":"2026-08-24T01:46:52.622212545Z"},"can_transition_to_ready":true}}}
```

## 期望行为

首条观测的审计写入失败后，该观测不应占用培养周期，也不应出现在后续报告中；同一周期的正常补录应能够成功。
