# 修复前故障复现（Docker）

## 项目与标准命令

- 验证日期：2026 年 8 月 24 日
- 验证平台：Docker Desktop，`linux/arm64`
- 构建命令：`docker build --progress=plain -f benzhi.Dockerfile -t go-mycelium-013-bug:20260824 .`
- 服务命令：`docker run --rm --name mycelium-013 -d -p 18163:18163 go-mycelium-013-bug:20260824 sh -c 'go run ./cmd/incubation-server'`

## 环境构建与编译

容器内实际构建通过：

```text
go version go1.26.2 linux/arm64
go build ./...
```

## 故障触发步骤

服务就绪后，先读取演示培养批次的事件记录，随后查看该批次的报告，并再次读取同一事件记录：

```bash
curl -i http://127.0.0.1:18163/cultures/demo-culture/events
curl -i http://127.0.0.1:18163/cultures/demo-culture/report
curl -i http://127.0.0.1:18163/cultures/demo-culture/events
```

## 实际错误输出

```text
event history before report:
HTTP/1.1 200 OK
Content-Type: application/json
Date: Mon, 24 Aug 2026 01:50:42 GMT
Content-Length: 330

{"status":"events","data":{"count":2,"culture_id":"demo-culture","items":[{"culture_id":"demo-culture","type":"culture_registered","detail":"seed culture registered","at":"2026-08-24T01:50:42.190721221Z"},{"culture_id":"demo-culture","type":"chamber_assigned","detail":"chamber assigned","at":"2026-08-24T01:50:42.190723763Z"}]}}


report response:
HTTP/1.1 200 OK
Content-Type: application/json
Date: Mon, 24 Aug 2026 01:50:42 GMT
Content-Length: 1725

{"status":"culture_report","data":{"culture_id":"demo-culture","event_count":2,"release_path":"/cultures/demo-culture/release","report":{"culture":{"id":"demo-culture","species":"oyster","protocol":{"name":"fast","target_cycles":2,"minimum_coverage":62,"stable_observations":1,"minimum_temperature":21,"maximum_temperature":26,"minimum_humidity":68,"maximum_humidity":90},"state":"assigned","chamber_id":"chamber-a","current_cycle":0,"observations":null,"stable_streak":0,"created_at":"2026-08-24T01:50:42.190708638Z","updated_at":"2026-08-24T01:50:42.190723096Z"},"display_state":"assigned","trend":"insufficient","observation_window":{"start_cycle":0,"end_cycle":0,"stable":false,"coverage":{"minimum":0,"maximum":0,"average":0,"latest":0,"samples":0},"moisture":{"dry":0,"balanced":0,"wet":0,"dominant":"balanced"}},"readiness":{"assigned":true,"target_cycles_met":false,"stable_evidence_met":false,"coverage_met":false,"complete":false,"missing":["complete target cycles","record stable observations","reach minimum coverage"]},"events":{"total":2,"lifecycle":2,"latest":"chamber_assigned","types":["chamber_assigned","culture_registered"]},"latest_event":{"culture_id":"demo-culture","type":"chamber_assigned","detail":"chamber assigned","at":"2026-08-24T01:50:42.190723763Z"},"timeline":{"entries":[{"culture_id":"demo-culture","type":"chamber_assigned","detail":"chamber assigned","at":"2026-08-24T01:50:42.190723763Z"},{"culture_id":"demo-culture","type":"culture_registered","detail":"seed culture registered","at":"2026-08-24T01:50:42.190721221Z"}],"newest":{"culture_id":"demo-culture","type":"chamber_assigned","detail":"chamber assigned","at":"2026-08-24T01:50:42.190723763Z"}},"can_transition_to_ready":true}}}


event history after report:
HTTP/1.1 200 OK
Content-Type: application/json
Date: Mon, 24 Aug 2026 01:50:42 GMT
Content-Length: 330

{"status":"events","data":{"count":2,"culture_id":"demo-culture","items":[{"culture_id":"demo-culture","type":"chamber_assigned","detail":"chamber assigned","at":"2026-08-24T01:50:42.190723763Z"},{"culture_id":"demo-culture","type":"culture_registered","detail":"seed culture registered","at":"2026-08-24T01:50:42.190721221Z"}]}}
```

## 期望行为

查看只读报告不应改变已落账事件的顺序；同一培养批次在报告前后返回的事件历史应保持一致。
