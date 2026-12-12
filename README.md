# 易客 SSL OpenAPI SDK

易客 SSL 官方 SDK 面向需要在应用或自动化任务中管理证书的开发者。Go、Java、Python 和 PHP 客户端均支持 17 个公开操作，涵盖证书查询、申请、签发、续签、下载、吊销和删除，以及异步操作结果查询。

## 选择 SDK

各语言的快速入门均以「拉取最新证书」为例，包含安装命令、权限配置、可直接运行的示例和条件下载说明。

| 语言 | 最低版本 | 安装坐标 | 接入文档 | 方法与参数 |
| --- | --- | --- | --- | --- |
| Go | 1.14 | [`github.com/PinFong/ekssl-sdk/go`](https://pkg.go.dev/github.com/PinFong/ekssl-sdk/go) | [Go 快速入门](go/README.md) | [Go API](go/API.md) |
| Java | 8 | [`com.pinfong:ekssl-sdk`](https://central.sonatype.com/artifact/com.pinfong/ekssl-sdk) | [Java 快速入门](java/README.md) | [Java API](java/API.md) |
| Python | 3.8 | [`ekssl-sdk`](https://pypi.org/project/ekssl-sdk/) | [Python 快速入门](python/README.md) | [Python API](python/API.md) |
| PHP | 7.4 | [`ekssl/sdk`](https://packagist.org/packages/ekssl/sdk) | [PHP 快速入门](php/README.md) | [PHP API](php/API.md) |

## 拉取最新证书

1. 在控制台的[账号设置](https://ekssl.com/console/account?section=downloads)中创建 OpenAPI KEY。仅需拉取最新证书时，勾选「拉取最新 PEM」（`delivery`）即可。
2. 将 KEY 注入运行环境的 `EKSSL_API_KEY`，从已签发证书的详情页复制证书 ID。SDK 默认访问 `https://openapi.ekssl.com/v1`。
3. 按所选语言的快速入门运行示例。首次下载成功时显示 `200 已更新`。在同一目录再次运行，若证书版本未变且本地缓存有效，则显示 `304 未更新`，保留原文件。

**保护凭据和私钥。** 具有 `delivery` 权限的 KEY 可拉取账号内可交付的证书，证书包可能包含私钥。请使用仅运行账号可访问的目录，避免将 KEY、证书包或私钥写入源码、日志和构建产物。

## 在应用中使用

- **条件下载**　SDK 将证书包分块写入应用提供的目标，写入完成后返回，由应用关闭目标。示例程序另行管理临时文件、ZIP 基础校验和本地缓存。若应用只想检查版本，可直接调用对应的 `HEAD` 方法。
- **写入与重试**　需要幂等编号的操作可由应用提供 `Idempotency-Key`，省略时由 SDK 生成。网络中断和可重试的 `429` 共用最多 2 次额外尝试。收到 `operation_id` 后，按操作号查询结果。
- **网络配置**　默认启用 TLS 1.2 及以上版本，校验证书链和主机名。建议复用客户端，以便复用连接。DNS 缓存和连接池沿用运行时策略。各语言快速入门介绍了超时、代理和自定义传输的配置方式。

## 参考资料

[开发者文档](https://ekssl.com/docs/api) · [无需 KEY 的请求预览](https://ekssl.com/docs/api/try) · [版本说明](CHANGELOG.md) · [Apache-2.0 许可证](LICENSE)
