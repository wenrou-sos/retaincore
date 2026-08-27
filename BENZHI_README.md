基于 Go 实现的数据保留治理 Web 项目，一款控制平面服务，完成数据资产登记、保留策略、法务冻结、清除调度与审计留证。

# RetainCore 评测环境

构建评测镜像：

```bash
./build_benzhi_docker.sh retaincore-benzhi linux/amd64
```

进入环境：

```bash
docker run --rm -it retaincore-benzhi
```

构建全部 Go 包：`go build ./...`。

执行全部测试：`go test ./... -count=1`。
