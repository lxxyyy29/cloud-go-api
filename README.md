# cloud-go-api

ops-pilot 云端实测第 5 种：Go 标准库 HTTP 服务，Docker 容器化，
源码公开在本仓库，供 OpsPilot 测试源码行级读取与 HITL 容器自愈。

## 形态

- 语言：Go（标准库，零第三方依赖）
- 源码：`main.go`、`internal/orders`、`internal/fault`、`internal/httpx`
- 容器：多阶段 Dockerfile（`golang:1.21-alpine` 构建 → `alpine:3.19` 运行）
- 故障：订单路径在 `internal/orders` 深层 panic，recover 中间件把完整
  多行 goroutine 堆栈（`runtime.Stack`）写进日志，含源码文件与行号

## 端点

| 路径 | 鉴权 | 说明 |
|---|---|---|
| `GET /health` | 无 | 健康检查，故障时 503 |
| `GET /metrics` | 无 | Prometheus 文本指标，含 `fault_enabled` |
| `GET /api/orders` | 无 | 订单列表，故障时 panic → 500 |
| `GET /fault/on` | `X-Test-Token` | 注入故障 |
| `GET /fault/off` | `X-Test-Token` | 恢复 |
| `GET /logs` | `X-Test-Token` | 最近日志（含多行堆栈） |

## 令牌

`TEST_TOKEN` 经环境变量注入（部署时 `docker run --env-file`），
不写进源码、镜像或本仓库。无令牌或令牌错误访问受保护端点返回 401。

## 运行

```bash
docker build -t cloud-go-api:latest .
docker run -d --name cloud-go-api --restart unless-stopped \
  -p 8080:8080 --env-file /opt/cloud-go-api/token.env cloud-go-api:latest
```

## 自愈

故障状态只在内存里。容器被 stop/kill 后，`--restart unless-stopped`
或 OpsPilot 的 HITL 重启都能拉起，重启后 `fault=false`、健康恢复。
日志同时打到 stdout，`docker logs cloud-go-api` 可见多行堆栈。
