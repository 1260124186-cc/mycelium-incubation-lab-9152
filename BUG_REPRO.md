# 修复前故障复现（Docker）

## 项目与标准命令

- 验证日期：2026 年 8 月 24 日
- 验证平台：Docker Desktop，`linux/arm64`
- 构建命令：`docker build --progress=plain -f benzhi.Dockerfile -t go-mycelium-011-bug:20260824 .`
- 服务命令：`docker run --rm --name mycelium-011 -d -p 18163:18163 go-mycelium-011-bug:20260824 sh -c 'go run ./cmd/incubation-server'`

## 环境构建与编译

容器内实际构建通过：

```text
go version go1.26.2 linux/arm64
go build ./...
```

## 故障触发步骤

服务就绪后，先查询尚无读数的环境报告，随后提交一条有效读数并再次查询：

```bash
curl -i http://127.0.0.1:18163/cultures/demo-culture/environment

curl -i -X POST http://127.0.0.1:18163/cultures/demo-culture/environment \
  -H 'Content-Type: application/json' \
  -d '{"temperature":23.5,"humidity":78,"co2":720,"airflow":0.6,"contamination":0.01,"source":"sensor-a"}'

curl -i http://127.0.0.1:18163/cultures/demo-culture/environment
```

## 实际错误输出

```text
initial environment report response:
HTTP/1.1 503 Service Unavailable
Content-Type: application/json
Date: Mon, 24 Aug 2026 01:48:42 GMT
Content-Length: 108

{"status":"environment_pending","error":"environmental evidence is not ready for culture \"demo-culture\""}


reading response:
HTTP/1.1 200 OK
Content-Type: application/json
Date: Mon, 24 Aug 2026 01:48:42 GMT
Content-Length: 1062

{"status":"environment_recorded","data":{"culture_id":"demo-culture","captured_at":"2026-08-24T01:48:42.630439013Z","signals":[{"signal":"temperature","value":23.5,"band":"target","delta":0,"unit":"celsius","within_safety":true,"within_target":true,"message":"temperature is in the target band"},{"signal":"humidity","value":78,"band":"target","delta":-6,"unit":"percent","within_safety":true,"within_target":true,"message":"humidity is in the target band"},{"signal":"co2","value":720,"band":"target","delta":-130,"unit":"ppm","within_safety":true,"within_target":true,"message":"co2 is in the target band"},{"signal":"airflow","value":0.6,"band":"high","delta":0.38,"unit":"mps","within_safety":true,"within_target":false,"message":"airflow is above the target band"},{"signal":"contamination","value":0.01,"band":"high","delta":0,"unit":"percent","within_safety":true,"within_target":false,"message":"contamination needs observation"}],"stable":false,"safe":true,"score":76,"attention":["airflow is above the target band","contamination needs observation"]}}


environment report after first reading response:
HTTP/1.1 503 Service Unavailable
Content-Type: application/json
Date: Mon, 24 Aug 2026 01:48:42 GMT
Content-Length: 108

{"status":"environment_pending","error":"environmental evidence is not ready for culture \"demo-culture\""}
```

## 期望行为

提交第一条有效环境读数后，下一次环境报告查询应返回包含该读数的报告，而不是继续提示等待证据。
