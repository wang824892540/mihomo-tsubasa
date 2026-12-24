# Mihomo + Tsubasa 实验版
2026-12-24，为个人非商业研究构建。未经额外授权不要共享或公开分发。本包没有 Clash Party 界面、订阅或可用密码。
基于 Mihomo v1.19.24 与 Tsubasa v1.310.34。保留两份许可及 Tsubasa NOTICE。修改 Mihomo 的 adapter/parser.go、constant/adapters.go、go.mod、go.sum，新增 adapter/outbound/tsubasa*.go；归档排除上游 .github 自动化目录。
在源码目录下使用 Windows PowerShell 和 Go 1.27.3
    cd mihomo-1.19.24
    $env:CGO_ENABLED='0'
    go test -mod=readonly ./adapter/outbound -run TestTsubasa
    go build -trimpath -buildvcs=false -mod=readonly -ldflags '-s -w' -o ../mihomo.exe .
模块下载需要网络。预编译包只包含内核及示例与许可。将 tsubasa.example.yaml 复制为 config.local.yaml，在本机填写服务器和密码，按实际情况调整端口等参数。请勿将实际配置提交到 Git。
    .\mihomo.exe -t -d . -f .\config.local.yaml
    .\mihomo.exe -d . -f .\config.local.yaml
本机回环 17891，无身份验证。需要对端支持 streams 及 datagrams。UDP 每个关联最多 64 个目标，不提供分片回退。未经 TUN、长时稳定性或休眠恢复验证。独立示例仅测试原生出站，不包含订阅规则。
