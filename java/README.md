# 易客 SSL Java SDK

支持 Java 8 及以上版本。通过 [Maven Central](https://central.sonatype.com/artifact/com.pinfong/ekssl-sdk) 引入 `com.pinfong:ekssl-sdk`，在代码中导入 `com.ekssl.sdk` 包。Maven 自动解析 OkHttp 和 Gson 依赖。

## 安装

已有 Maven 工程时，将下方的 `<dependency>` 节点加入 `pom.xml` 的 `<dependencies>`。从空目录开始时，可将完整示例保存为 `pom.xml`。

```xml
<project xmlns="http://maven.apache.org/POM/4.0.0">
  <modelVersion>4.0.0</modelVersion>
  <groupId>com.example</groupId>
  <artifactId>cert-sync</artifactId>
  <version>1.0.0</version>
  <dependencies>
    <dependency>
      <groupId>com.pinfong</groupId>
      <artifactId>ekssl-sdk</artifactId>
      <version>0.1.1</version>
    </dependency>
  </dependencies>
</project>
```

在 `pom.xml` 所在目录运行以下命令，将依赖的类路径保存到 `classpath.txt`，供后续命令使用。

```sh
mvn org.apache.maven.plugins:maven-dependency-plugin:3.7.0:build-classpath \
  -Dmdep.outputFile=classpath.txt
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
java -cp "$(cat classpath.txt)" com.ekssl.sdk.examples.PullLatest \
  CERTIFICATE_ID "$HOME/.ekssl/certs"
```

| 运行结果 | 本地文件 |
| --- | --- |
| `200 已更新` | 首次下载或版本更新。示例检查下载长度和 ZIP 基本结构后，保存 `证书ID.zip`，并将入口、SHA-256 摘要和 ETag 写入 `证书ID.zip.state`。 |
| `304 未更新` | 再次运行时，本地缓存有效且服务端版本未变。证书包和状态文件均保持不变。 |

示例仅支持普通非分卷 ZIP，不逐项检查 CRC。下载或校验失败时，示例保留原文件。若本地文件缺失、摘要不符或入口已变，下次运行会重新下载。

若进程异常退出并留下 `证书ID.zip.lock` 空目录，请先确认没有其他进程正在拉取同一证书，再移除该空目录并重试。

## 在应用中检查版本

将以下代码保存为 `CheckLatest.java`，替换证书 ID。`headLatest` 只读取版本信息，不下载证书包。

```java
import com.ekssl.sdk.Download;
import com.ekssl.sdk.EksslClient;
import java.io.IOException;

public class CheckLatest {
    public static void main(String[] args) throws IOException {
        EksslClient client = new EksslClient();
        Download result = client.headLatest("CERTIFICATE_ID");
        System.out.println(result.version + " " + result.etag);
    }
}
```

在 macOS 或 Linux 上，运行以下命令编译并执行示例。

```sh
javac -cp "$(cat classpath.txt)" CheckLatest.java
java -cp ".:$(cat classpath.txt)" CheckLatest
```

## 条件下载

使用 `client.downloadLatest(certificateId, target)` 将 ZIP 写入 `OutputStream`。已有有效的本地副本时，调用 `client.downloadLatest(certificateId, target, etag)`，原样传入该副本对应的 ETag（含引号）。

若返回的 `Download` 对象中 `notModified` 为 `true`，则没有写入任何字节。否则可读取 `bytesWritten` 和 `etag`。如需指定版本，使用 `downloadVersion`，版本号传入整数，例如 `1L`。

应用负责关闭写入目标。请写入独立的临时文件，成功关闭并校验后再替换原件。下载中断时丢弃未完成的文件。完整的文件管理流程见[拉取示例源码](https://github.com/PinFong/ekssl-sdk/blob/java/v0.1.1/java/src/main/java/com/ekssl/sdk/examples/PullLatest.java)。

## 写操作与错误处理

JSON 方法返回 `ApiResponse`，其中 `data` 为 Gson 的 `JsonObject`。写入时使用 `Map<String, ?>` 传入请求体。需要幂等编号的方法可将 `idempotencyKey` 作为最后一个参数，省略时由 SDK 生成。收到 `operation_id` 后，调用 `client.getOperation(operationId)` 查询结果。

网络中断和限流合计最多额外重试 2 次。收到 `429` 时，仅在 `Retry-After` 有效、剩余时间和次数允许时等待并重试。若写入结果未知，重试同一操作时须复用原幂等编号和请求内容。

优先捕获 `ApiException`，读取 `status`、`code`、`requestId` 和 `retryAfter`。再捕获其父类 `RequestException` 处理传输或响应错误。两类异常均保留 `idempotencyKey`，其余 I/O 错误按 `IOException` 处理。

若收到 `403`，请先核对 KEY 的权限和来源 IP 限制。排查问题时可记录请求编号，请勿记录 KEY 或证书包内容。

## 客户端配置

默认入口为 `https://openapi.ekssl.com/v1`。命令行示例可通过 `EKSSL_BASE_URL` 指定可信入口。如需在应用中使用其他入口，显式设置 `baseUrl(url)` 并保留 `/v1` 路径。

`new EksslClient()` 读取 `EKSSL_API_KEY`。需要自定义配置时，使用 `new EksslClient.Builder(key)` 设置参数，调用 `build()` 创建实例。建议跨线程复用同一个客户端。

| 方法 | 用途 |
| --- | --- |
| `baseUrl(url)` | 指定入口地址。 |
| `timeoutsMillis(connect, read, total)` | 以毫秒设置连接超时、读取空闲超时和网络总时限，默认值分别为 `5000`、`65000`、`90000`。 |
| `httpClient(client)` | 传入 `OkHttpClient`，复用专用 DNS、代理、信任库和连接池配置。 |

默认使用 TLS 1.2 及以上版本，校验证书链和主机名。DNS 缓存由运行时管理。重试和等待均计入网络总时限。

[全部 17 个操作](https://github.com/PinFong/ekssl-sdk/blob/java/v0.1.1/java/API.md) · [开发者文档](https://ekssl.com/docs/api) · [请求预览](https://ekssl.com/docs/api/try) · [Apache-2.0 许可证](https://github.com/PinFong/ekssl-sdk/blob/java/v0.1.1/LICENSE)
