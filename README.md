# schemavault

模式版本库。在本机目录用 SQLite 记录状态、用预写日志保证进程被杀死后仍能恢复，
时钟默认北京时间。提供 HTTP 服务与内嵌运维页挂在 `/`。

本仓按 **Tier A** 门槛验收，宿主端口写死 **18112**。

## 构建 / 运行 / 测试

```bash
go build ./...
go test ./...
go vet ./...
```

容器方式：

```bash
docker compose up -d --build --wait
curl -s http://127.0.0.1:18112/health
```

## 接口

- `GET  /health` 健康概要
- `POST /v1/subjects`  登记版本 `{"subject","schema"}`
- `GET  /v1/subjects?subject=X`  列出版本
- `POST /v1/compat`  兼容检查 `{"subject","schema"}`
- `GET  /v1/versions?subject=X&version=N`  读取版本

## 持久化

- `schema.sqlite`：状态主存（modernc.org/sqlite，纯 Go，无 CGO）。
- `journal.wal`：应用层预写日志，写路径先追加并 fsync 再落库；
  重新 Open 会重放日志，使最后一次成功提交可见。

时钟 Asia/Shanghai。Go 语言版本（go.mod）：`go 1.22`。
不要使用项目自带的 Dockerfile 做评测构建，必须 `docker build -f benzhi.Dockerfile`。
