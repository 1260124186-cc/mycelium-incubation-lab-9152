# mycelium-incubation-lab-9152 Docker 交付说明

## 项目概览
- Mycelium Incubation Lab 是一个用于演示实验室菌丝培养流程的 Go HTTP 服务。培养技术员登记培养批次，舱室管理员分配培养舱并提交观测，实验负责人推进培养周期并确认是否可以交接。
- Go module: `example.com/mycelium-incubation-lab`

## 标准命令

```bash
go build ./...
go test ./...
```

## 实际启动入口

```bash
go run ./cmd/incubation-server
```

## Docker 构建

```bash
./build_benzhi_docker.sh mycelium-incubation-lab-9152-benzhi linux/amd64
docker run --rm -it mycelium-incubation-lab-9152-benzhi bash
```

## 环境

- 基础镜像: `golang:1.26.2`
- 依赖在镜像构建阶段预下载，容器内可直接执行 Go 构建和测试命令。
- 代码目录: `/app`
- 源码中检测到的服务端口: `70`, `83`, `84`, `18163`
