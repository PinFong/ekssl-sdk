# 易客 SSL Python SDK

支持 Python 3.8 及以上版本，使用 HTTPX 同步客户端。从 PyPI 安装 [`ekssl-sdk`](https://pypi.org/project/ekssl-sdk/)，在代码中导入 `ekssl`。

## 安装

在所用的 Python 环境中执行以下命令。

```sh
python -m pip install ekssl-sdk==0.1.1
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
python -m ekssl.pull_latest CERTIFICATE_ID "$HOME/.ekssl/certs"
```

| 运行结果 | 本地文件 |
| --- | --- |
| `200 已更新` | 首次下载或版本更新。示例检查下载长度和 ZIP 基本结构后，保存 `证书ID.zip`，并将入口、SHA-256 摘要和 ETag 写入 `证书ID.zip.state`。 |
| `304 未更新` | 再次运行时，本地缓存有效且服务端版本未变。证书包和状态文件均保持不变。 |

示例仅支持普通非分卷 ZIP，不逐项检查 CRC。下载或校验失败时，示例保留原文件。若本地文件缺失、摘要不符或入口已变，下次运行会重新下载。

若进程异常退出并留下 `证书ID.zip.lock` 空目录，请先确认没有其他进程正在拉取同一证书，再移除该空目录并重试。

## 在应用中检查版本

替换证书 ID 后，运行以下代码。`head_latest` 只读取版本信息，不下载证书包。

```python
from ekssl import Client

with Client() as client:
    result = client.head_latest("CERTIFICATE_ID")
    print(result.version, result.etag)
```

## 条件下载

使用 `client.download_latest(certificate_id, target)` 将 ZIP 写入可写的二进制文件对象。已有有效的本地副本时，原样传入该副本对应的 ETag（含引号）。

调用 `client.download_latest(certificate_id, target, etag=previous_etag)` 后，若返回的 `result.not_modified` 为 `True`，则没有写入任何字节。否则可读取 `result.bytes_written` 和 `result.etag`。如需指定版本，使用 `download_version`，版本号传入整数，例如 `1`。

应用负责关闭写入目标。请写入独立的临时文件，成功关闭并校验后再替换原件。下载中断时丢弃未完成的文件。完整的文件管理流程见[拉取示例源码](https://github.com/PinFong/ekssl-sdk/blob/v0.1.1/python/src/ekssl/pull_latest.py)。

## 写操作与错误处理

JSON 方法返回 `Response`，通过 `response.data` 读取字典。需要幂等编号的写操作可指定关键字参数 `idempotency_key`，省略时由 SDK 生成。收到 `operation_id` 后，调用 `client.get_operation(operation_id)` 查询结果。

网络中断和限流合计最多额外重试 2 次。收到 `429` 时，仅在 `Retry-After` 有效、剩余时间和次数允许时等待并重试。若写入结果未知，重试同一操作时须复用原幂等编号和请求内容。

优先捕获 `ekssl.APIError`，读取 `status`、`code`、`request_id` 和 `retry_after`。再捕获其父类 `ekssl.RequestError` 处理传输或响应错误。两类异常均保留 `idempotency_key`。目标文件写入失败时，还需处理 `OSError`。

若收到 `403`，请先核对 KEY 的权限和来源 IP 限制。排查问题时可记录请求编号，请勿记录 KEY 或证书包内容。

## 客户端配置

默认入口为 `https://openapi.ekssl.com/v1`。命令行示例可通过 `EKSSL_BASE_URL` 指定可信入口。如需在应用中使用其他入口，显式设置 `base_url` 并保留 `/v1` 路径。

可在创建 `Client` 时指定下列参数。在同一个 `with` 代码块内发起多次请求即可复用连接，退出时自动关闭连接池。

| 参数 | 默认值与用途 |
| --- | --- |
| `api_key`、`base_url` | 默认读取 `EKSSL_API_KEY` 并使用正式入口。 |
| `connect_timeout`、`read_timeout`、`timeout` | 以秒设置连接超时、读取空闲超时和网络总时限，默认值分别为 `5`、`65`、`90`。 |
| `ca_file` | 指定可信 CA 证书文件，例如 `Client(ca_file="/path/to/ca.pem")`。 |
| `transport` | 传入自定义 HTTPX 同步传输，不能与 `ca_file` 同时使用。 |

默认使用 TLS 1.2 及以上版本，校验证书链和主机名。DNS 缓存由运行时管理。重试和等待均计入网络总时限。

自定义传输应遵守 HTTPX 各阶段超时和 `request.extensions["ekssl_deadline"]` 指定的绝对截止时间（以 `time.monotonic()` 的秒数为基准）。SDK 会在收到响应头和分块时检查时限，但无法强制中断自定义传输内部的阻塞调用。

[全部 17 个操作](https://github.com/PinFong/ekssl-sdk/blob/v0.1.1/python/API.md) · [开发者文档](https://ekssl.com/docs/api) · [请求预览](https://ekssl.com/docs/api/try) · [Apache-2.0 许可证](https://github.com/PinFong/ekssl-sdk/blob/v0.1.1/LICENSE)
