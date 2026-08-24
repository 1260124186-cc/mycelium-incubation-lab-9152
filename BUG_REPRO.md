# 修复前故障复现（Docker）

## 项目与标准命令

- 验证日期：2026 年 8 月 24 日
- 验证平台：Docker Desktop，`linux/arm64`
- 构建命令：`docker build --progress=plain -f benzhi.Dockerfile -t go-mycelium-incubation-lab__012-bug:20260823 .`
- 服务命令：`docker run --rm --name mycelium-012-repro-v2 -d -p 18163:18163 -e INCUBATION_ADDR=0.0.0.0:18163 go-mycelium-incubation-lab__012-bug:20260823 sh -c 'go run ./cmd/incubation-server'`

## 环境构建与编译

容器内实际构建通过：

```text
go version go1.26.2 linux/arm64
go build ./...
```

## 故障触发步骤

服务就绪后，先查看交接摘要；随后依次提交两个稳定观测并推进两个培养周期，确认培养状态已准备就绪后再次查看摘要：

```bash
curl -i http://127.0.0.1:18163/cultures/demo-culture/release
curl -i -X POST http://127.0.0.1:18163/cultures/demo-culture/observations -H 'Content-Type: application/json' -d '{"cycle":1,"coverage":78,"moisture":"balanced","note":"stable cycle one"}'
curl -i -X POST http://127.0.0.1:18163/cultures/demo-culture/advance
curl -i -X POST http://127.0.0.1:18163/cultures/demo-culture/observations -H 'Content-Type: application/json' -d '{"cycle":2,"coverage":80,"moisture":"balanced","note":"stable cycle two"}'
curl -i -X POST http://127.0.0.1:18163/cultures/demo-culture/advance
curl -i http://127.0.0.1:18163/cultures/demo-culture/release
```

## 实际错误输出

```text
initial release response:
HTTP/1.1 200 OK
Content-Type: application/json
Date: Mon, 24 Aug 2026 02:04:26 GMT
Content-Length: 369

{"status":"release","data":{"decision_reason":"handoff waits for final culture readiness","eligible":false,"summary":{"culture_id":"demo-culture","species":"oyster","chamber_id":"chamber-a","eligible":false,"reason":"handoff remains blocked by an earlier readiness review","completed_cycles":0,"stable_observations":0,"generated_at":"2026-08-24T02:04:26.463280958Z"}}}


cycle one observation:
HTTP/1.1 200 OK
Content-Type: application/json
Date: Mon, 24 Aug 2026 02:04:26 GMT
Content-Length: 560

{"status":"observation_recorded","data":{"id":"demo-culture","species":"oyster","protocol":{"name":"fast","target_cycles":2,"minimum_coverage":62,"stable_observations":1,"minimum_temperature":21,"maximum_temperature":26,"minimum_humidity":68,"maximum_humidity":90},"state":"incubating","chamber_id":"chamber-a","current_cycle":0,"observations":[{"culture_id":"demo-culture","cycle":1,"coverage":78,"moisture":"balanced","note":"stable cycle one"}],"stable_streak":1,"created_at":"2026-08-24T02:04:25.831993833Z","updated_at":"2026-08-24T02:04:26.479738458Z"}}


cycle one advance:
HTTP/1.1 200 OK
Content-Type: application/json
Date: Mon, 24 Aug 2026 02:04:26 GMT
Content-Length: 619

{"status":"cycle_advanced","data":{"culture":{"id":"demo-culture","species":"oyster","protocol":{"name":"fast","target_cycles":2,"minimum_coverage":62,"stable_observations":1,"minimum_temperature":21,"maximum_temperature":26,"minimum_humidity":68,"maximum_humidity":90},"state":"incubating","chamber_id":"chamber-a","current_cycle":1,"observations":[{"culture_id":"demo-culture","cycle":1,"coverage":78,"moisture":"balanced","note":"stable cycle one"}],"stable_streak":1,"created_at":"2026-08-24T02:04:25.831993833Z","updated_at":"2026-08-24T02:04:26.496617958Z"},"from_cycle":0,"readiness_before":false,"to_cycle":1}}


cycle two observation:
HTTP/1.1 200 OK
Content-Type: application/json
Date: Mon, 24 Aug 2026 02:04:26 GMT
Content-Length: 662

{"status":"observation_recorded","data":{"id":"demo-culture","species":"oyster","protocol":{"name":"fast","target_cycles":2,"minimum_coverage":62,"stable_observations":1,"minimum_temperature":21,"maximum_temperature":26,"minimum_humidity":68,"maximum_humidity":90},"state":"incubating","chamber_id":"chamber-a","current_cycle":1,"observations":[{"culture_id":"demo-culture","cycle":1,"coverage":78,"moisture":"balanced","note":"stable cycle one"},{"culture_id":"demo-culture","cycle":2,"coverage":80,"moisture":"balanced","note":"stable cycle two"}],"stable_streak":2,"created_at":"2026-08-24T02:04:25.831993833Z","updated_at":"2026-08-24T02:04:26.513191917Z"}}


cycle two advance:
HTTP/1.1 200 OK
Content-Type: application/json
Date: Mon, 24 Aug 2026 02:04:26 GMT
Content-Length: 716

{"status":"cycle_advanced","data":{"culture":{"id":"demo-culture","species":"oyster","protocol":{"name":"fast","target_cycles":2,"minimum_coverage":62,"stable_observations":1,"minimum_temperature":21,"maximum_temperature":26,"minimum_humidity":68,"maximum_humidity":90},"state":"ready","chamber_id":"chamber-a","current_cycle":2,"observations":[{"culture_id":"demo-culture","cycle":1,"coverage":78,"moisture":"balanced","note":"stable cycle one"},{"culture_id":"demo-culture","cycle":2,"coverage":80,"moisture":"balanced","note":"stable cycle two"}],"stable_streak":2,"created_at":"2026-08-24T02:04:25.831993833Z","updated_at":"2026-08-24T02:04:26.530640042Z"},"from_cycle":1,"readiness_before":false,"to_cycle":2}}


release after ready response:
HTTP/1.1 200 OK
Content-Type: application/json
Date: Mon, 24 Aug 2026 02:04:26 GMT
Content-Length: 382

{"status":"release","data":{"decision_reason":"handoff remains blocked by an earlier readiness review","eligible":false,"summary":{"culture_id":"demo-culture","species":"oyster","chamber_id":"chamber-a","eligible":false,"reason":"handoff remains blocked by an earlier readiness review","completed_cycles":2,"stable_observations":2,"generated_at":"2026-08-24T02:04:26.546112958Z"}}}
```
