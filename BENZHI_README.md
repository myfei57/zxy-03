# ContentMod

ContentMod 是内容审核工作流平台，负责 UGC 内容入库、机审规则自动判定、人审队列与
分配、SLA 升级、终审与申诉、封禁名单同步和审计，运营控制台提供内容、审核、封禁和
SLA 页面。

## 构建与运行

```bash
go build -mod=vendor ./...
go test -mod=vendor -count=1 ./...
go vet -mod=vendor ./...
```

启动服务：

```bash
go run ./cmd/contentmod -addr :8080 -data ./data
```

健康检查：`curl http://localhost:8080/healthz`

## Docker

```bash
bash build_benzhi_docker.sh contentmod linux/amd64
docker run --rm -p 8080:8080 contentmod bash -c 'go run ./cmd/contentmod -addr :8080 -data /tmp/data'
```
