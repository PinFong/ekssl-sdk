# 易客 SSL Go SDK

使用 Go 1.14 或更高版本，仅依赖 Go 标准库。SDK 的模块路径是 [`github.com/PinFong/ekssl-sdk/go`](https://pkg.go.dev/github.com/PinFong/ekssl-sdk/go)，导入后的包名为 `ekssl`。

## 安装

在已有 `go.mod` 的目录中运行安装命令。若从空目录开始，先执行 `go mod init example.com/cert-sync`。使用 Go 1.14 时可设置 `GO111MODULE=on` 启用模块模式。

```sh
go get github.com/PinFong/ekssl-sdk/go@v0.1.1
```

## 配置访问权限

1. 打开控制台的[账号设置](https://ekssl.com/console/account?section=downloads)，在「OpenAPI KEY」中选择「新建 KEY」。本示例只需「拉取最新 PEM」（`delivery`）权限。
2. 通过密钥管理工具将 KEY 注入环境变量 `EKSSL_API_KEY`。本地运行时也可在 Bash 中按以下方式输入，避免将 KEY 写入命令历史。

```bash
read -r -s -p 'OpenAPI KEY: ' EKSSL_API_KEY
echo
export EKSSL_API_KEY
```

## 拉取最新证书

在已签发证书的详情页复制证书 ID，将下文的 `CERTIFICATE_ID` 替换为该值。

证书包可能包含私钥。请使用仅运行账号可访问的目录。以下命令将文件保存到 `$HOME/.ekssl/certs`，省略输出目录时将写入当前目录。

```sh
go run github.com/PinFong/ekssl-sdk/go/examples/pull-latest CERTIFICATE_ID "$HOME/.ekssl/certs"
```

| 运行结果 | 本地文件 |
| --- | --- |
| `200 已更新` | 首次下载或版本更新。示例检查下载长度和 ZIP 基本结构后，保存 `证书ID.zip`，并将入口、SHA-256 摘要和 ETag 写入 `证书ID.zip.state`。 |
| `304 未更新` | 再次运行时，本地缓存有效且服务端版本未变。证书包和状态文件均保持不变。 |

示例仅支持普通非分卷 ZIP，不逐项检查 CRC。下载或校验失败时，示例保留原文件。若本地文件缺失、摘要不符或入口已变，下次运行会重新下载。

若进程异常退出并留下 `证书ID.zip.lock` 空目录，请先确认没有其他进程正在拉取同一证书，再移除该空目录并重试。

## 在应用中检查版本

将以下代码保存为 `main.go`，替换证书 ID 后运行 `go run main.go`。`HeadLatest` 只读取版本信息，不下载证书包。

```go
package main

import (
	"context"
	"fmt"
	"log"

	ekssl "github.com/PinFong/ekssl-sdk/go"
)

func main() {
	client, err := ekssl.NewClient(ekssl.Config{})
	if err != nil {
		log.Fatal(err)
	}
	defer client.CloseIdleConnections()

	meta, err := client.HeadLatest(context.Background(), "CERTIFICATE_ID", "")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(meta.CertificateVersion, meta.ETag)
}
```

## 条件下载

使用 `client.DownloadLatest(ctx, certificateID, target, etag)` 将 ZIP 写入 `io.Writer`。首次下载传入空字符串。已有有效的本地副本时，原样传入该副本对应的 `ETag`（含引号）。

调用成功后，若 `meta.NotModified` 为 `true`，则没有写入任何字节。否则可读取 `meta.BytesWritten` 和 `meta.ETag`。如需指定版本，使用 `DownloadVersion`，版本号传入整数，例如 `1`。

应用负责关闭写入目标。请写入独立的临时文件，成功关闭并校验后再替换原件。下载中断时丢弃未完成的文件。完整的文件管理流程见[拉取示例源码](https://github.com/PinFong/ekssl-sdk/blob/go/v0.1.1/go/examples/pull-latest/main.go)。

## 写操作与错误处理

需要幂等编号的写操作可在请求结构中设置 `IdempotencyKey`，留空时由 SDK 生成。收到 `operation_id` 后，调用 `client.GetOperation(ctx, operationID)` 查询结果。

网络中断和限流合计最多额外重试 2 次。收到 `429` 时，仅在 `Retry-After` 有效、剩余时间和次数允许时等待并重试。若写入结果未知，重试同一操作时须复用原幂等编号和请求内容。

JSON 方法返回对应的结果结构，调用 `ResponseMetadata()` 可读取 HTTP 元数据。用 `errors.As` 匹配 `*ekssl.APIError`，查看 `StatusCode`、`Code`、`RequestID` 和 `RetryAfter`。写请求发生传输错误时，可从 `*ekssl.RequestError` 读取 `IdempotencyKey`。

若收到 `403`，请先核对 KEY 的权限和来源 IP 限制。排查问题时可记录请求编号，请勿记录 KEY 或证书包内容。

## 客户端配置

默认入口为 `https://openapi.ekssl.com/v1`。命令行示例可通过 `EKSSL_BASE_URL` 指定可信入口。如需在应用中使用其他入口，显式设置 `BaseURL` 并保留 `/v1` 路径。

通过 `ekssl.Config` 调整客户端。多个 goroutine 可复用同一个客户端。需要更短的截止时间或主动取消时，使用 `context.Context`。

| 字段 | 默认值与用途 |
| --- | --- |
| `APIKey`、`BaseURL` | 默认读取 `EKSSL_API_KEY` 并使用正式入口。 |
| `ConnectTimeout`、`ReadTimeout`、`Timeout` | 类型为 `time.Duration`，分别对应连接超时、读取空闲超时和网络总时限。默认值为 5 秒、65 秒、90 秒。 |
| `Transport` | 可传入 `http.RoundTripper`，自行配置 DNS、代理、TLS、连接建立和响应头等待时间。自定义传输应响应请求上下文的取消信号。 |

默认使用 TLS 1.2 及以上版本，校验证书链和主机名。DNS 缓存由运行时管理。重试和等待均计入网络总时限。

[全部 17 个操作](https://github.com/PinFong/ekssl-sdk/blob/go/v0.1.1/go/API.md) · [开发者文档](https://ekssl.com/docs/api) · [请求预览](https://ekssl.com/docs/api/try) · [Apache-2.0 许可证](https://github.com/PinFong/ekssl-sdk/blob/go/v0.1.1/LICENSE)
