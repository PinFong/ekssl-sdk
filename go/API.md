# Go SDK 接口参考

每个方法对应一个公开操作。以下签名与本语言的发布源码同时生成。
写请求可提供幂等编号。省略时由 SDK 生成，重试复用同一编号。

<a id="operation-capabilities"></a>

## 查询 CA 和产品能力

`GetCapabilities(ctx context.Context) (*GetCapabilitiesResult, error)`

`GET /v1/capabilities` · `capabilities` · 权限 `read`。

- `200` 请求已处理。响应字段包括 `auto_renew_available`、`cas`、`default_ca`、`default_ca_directory`。

<a id="operation-list"></a>

## 分页查询证书

`ListCertificates(ctx context.Context, options ListCertificatesOptions) (*ListCertificatesResult, error)`

`GET /v1/certificates` · `list` · 权限 `read`。

参数包括 `q` (query，可选)、`status` (query，可选) all / valid / expiring / applying / expired / revoked / deployable / renewal_failed / attention、`ca` (query，可选)、`project_id` (query，可选)、`limit` (query，可选)、`offset` (query，可选)。

- `200` 请求已处理。响应字段包括 `active_count`、`certificates`、`limit`、`offset`、`refresh_after_ms`、`total`。

<a id="operation-detail"></a>

## 查看证书及其操作条件

`GetCertificate(ctx context.Context, certificateID string) (*GetCertificateResult, error)`

`GET /v1/certificates/{id}` · `detail` · 权限 `read`。

参数包括 `id` (path，必填)。

- `200` 请求已处理。响应字段包括 `can_deploy`、`certificate`、`confirmation_key`、`issue_retry_at`、`retry`、`submissions`、`verification`、`versions`。

<a id="operation-versions"></a>

## 查看版本历史

`ListVersions(ctx context.Context, certificateID string) (*ListVersionsResult, error)`

`GET /v1/certificates/{id}/versions` · `versions` · 权限 `read`。

参数包括 `id` (path，必填)。

- `200` 请求已处理。响应字段包括 `versions`。

<a id="operation-create"></a>

## 创建证书草稿

`CreateDraft(ctx context.Context, body CreateDraftRequest) (*CreateDraftResult, error)`

`POST /v1/certificates` · `create` · 权限 `draft`。

参数包括 `Idempotency-Key` (header，必填)。

JSON 请求字段包括 `ca`、`csr_pem`、`domains`、`key_algorithm`、`key_source`、`profile`、`validation_methods`。

- `201` 请求已处理。响应字段包括 `certificate`、`operation_id`、`verification`。

- `202` 返回受理结果或同一幂等请求的操作状态，重放时操作可能已完成。响应字段包括 `certificate_id`、`code`、`error`、`kind`、`message`、`operation_id`、`retry`、`retry_at`、`state`、`task_id`、`task_source`、`version_number`。

<a id="operation-draft"></a>

## 保存草稿

`UpdateDraft(ctx context.Context, certificateID string, body UpdateDraftRequest) (*UpdateDraftResult, error)`

`PUT /v1/certificates/{id}/draft` · `draft` · 权限 `draft`。

参数包括 `id` (path，必填)、`Idempotency-Key` (header，必填)。

JSON 请求字段包括 `ca`（必填）、`csr_pem`、`domains`、`key_algorithm`、`key_source`、`profile`、`revision`（必填）、`validation_methods`。

- `200` 请求已处理。响应字段包括 `certificate`、`operation_id`、`verification`。

- `202` 返回受理结果或同一幂等请求的操作状态，重放时操作可能已完成。响应字段包括 `certificate_id`、`code`、`error`、`kind`、`message`、`operation_id`、`retry`、`retry_at`、`state`、`task_id`、`task_source`、`version_number`。

<a id="operation-abandon"></a>

## 放弃明确失败的申请

`AbandonDraft(ctx context.Context, certificateID string, body AbandonDraftRequest) (*AbandonDraftResult, error)`

`POST /v1/certificates/{id}/abandon` · `abandon` · 权限 `draft`。

参数包括 `id` (path，必填)、`Idempotency-Key` (header，必填)。

JSON 请求字段包括 `confirmed`（必填）、`revision`（必填）、`task_id`。

- `200` 请求已处理。响应字段包括 `message`、`operation_id`。

- `202` 返回受理结果或同一幂等请求的操作状态，重放时操作可能已完成。响应字段包括 `certificate_id`、`code`、`error`、`kind`、`message`、`operation_id`、`retry`、`retry_at`、`state`、`task_id`、`task_source`、`version_number`。

<a id="operation-check"></a>

## 检查 DNS、HTTP 和 CAA

`CheckValidation(ctx context.Context, certificateID string) (*CheckValidationResult, error)`

`POST /v1/certificates/{id}/check` · `check` · 权限 `check`。
需要 draft、issue 或 renew 中任一权限。

参数包括 `id` (path，必填)。

- `200` 请求已处理。响应字段包括 `confirmation_key`、`revision`、`verification`。

<a id="operation-issue"></a>

## 提交首次签发

`IssueCertificate(ctx context.Context, certificateID string, body IssueCertificateRequest) (*IssueCertificateResult, error)`

`POST /v1/certificates/{id}/issue` · `issue` · 权限 `issue`。

参数包括 `id` (path，必填)、`Idempotency-Key` (header，必填)。

JSON 请求字段包括 `accept_terms`（必填）、`acknowledge_ipv6`、`confirmation_key`（必填）、`revision`（必填）。

- `202` 返回受理结果或同一幂等请求的操作状态，重放时操作可能已完成。响应字段包括 `certificate`、`certificate_id`、`code`、`error`、`kind`、`message`、`operation_id`、`retry`、`retry_at`、`state`、`submission_id`、`submission_state`、`task_id`、`task_source`、`version_number`。

<a id="operation-renew"></a>

## 续签原证书

`RenewCertificate(ctx context.Context, certificateID string, body RenewCertificateRequest) (*RenewCertificateResult, error)`

`POST /v1/certificates/{id}/renew` · `renew` · 权限 `renew`。

参数包括 `id` (path，必填)、`Idempotency-Key` (header，必填)。

JSON 请求字段包括 `acknowledge_ipv6`、`confirmation_key`（必填）、`revision`（必填）。

- `202` 返回受理结果或同一幂等请求的操作状态，重放时操作可能已完成。响应字段包括 `certificate`、`certificate_id`、`code`、`error`、`kind`、`message`、`operation_id`、`retry`、`retry_at`、`state`、`submission_id`、`submission_state`、`task_id`、`task_source`、`version_number`。

<a id="operation-operation"></a>

## 按操作号查结果

`GetOperation(ctx context.Context, operationID string) (*GetOperationResult, error)`

`GET /v1/operations/{operation}` · `operation` · 权限 `operation`。
需要原操作对应的权限。

参数包括 `operation` (path，必填)。

- `200` 请求已处理。响应字段包括 `certificate_id`、`code`、`error`、`kind`、`message`、`operation_id`、`retry`、`retry_at`、`state`、`task_id`、`task_source`、`version_number`。

<a id="operation-delivery"></a>

## 列出可拉取的证书

`ListDeliverableCertificates(ctx context.Context, options ListDeliverableCertificatesOptions) (*ListDeliverableCertificatesResult, error)`

`GET /v1/delivery/certificates` · `delivery` · 权限 `delivery`。

参数包括 `limit` (query，可选)、`offset` (query，可选)。

- `200` 请求已处理。响应字段包括 `certificates`、`has_more`、`next_offset`。

<a id="operation-latest"></a>

## 下载最新 PEM

`DownloadLatest(ctx context.Context, certificateID string, target io.Writer, etag string) (*Metadata, error)`

`GET /v1/certificates/{id}/latest.zip` · `latest` · 权限 `delivery`。

参数包括 `id` (path，必填)、`If-None-Match` (header，可选)。

- `200` 请求已处理。

- `304` 已授权，版本未变化。

<a id="operation-head"></a>

## 检查最新版本

`HeadLatest(ctx context.Context, certificateID string, etag string) (*Metadata, error)`

`HEAD /v1/certificates/{id}/latest.zip` · `head` · 权限 `delivery`。

参数包括 `id` (path，必填)、`If-None-Match` (header，可选)。

- `200` 仅返回版本响应头。

- `304` 已授权，版本未变化。

<a id="operation-download"></a>

## 下载指定版本

`DownloadVersion(ctx context.Context, certificateID string, version int64, target io.Writer, format string) (*Metadata, error)`

`GET /v1/certificates/{id}/versions/{version}/download` · `download` · 权限 `download`。

参数包括 `id` (path，必填)、`version` (path，必填)，例如 `v1`、`format` (query，可选) pem / pfx / jks。

- `200` 请求已处理。

<a id="operation-revoke"></a>

## 吊销指定版本

`RevokeVersion(ctx context.Context, certificateID string, version int64, body RevokeVersionRequest) (*RevokeVersionResult, error)`

`POST /v1/certificates/{id}/versions/{version}/revoke` · `revoke` · 权限 `revoke`。
此版本的叶证书既没有 OCSP 地址，也没有 CRL 地址时返回 409，错误代码为 revocation_not_supported。无法确认时返回 revocation_eligibility_unknown。

参数包括 `id` (path，必填)、`version` (path，必填)，例如 `v1`、`Idempotency-Key` (header，必填)。

JSON 请求字段包括 `confirmed`（必填）、`expected_latest`、`reason`（必填）。

- `200` 请求已处理。响应字段包括 `operation_id`、`version`。

- `202` 返回受理结果或同一幂等请求的操作状态，重放时操作可能已完成。响应字段包括 `certificate_id`、`code`、`error`、`kind`、`message`、`operation_id`、`retry`、`retry_at`、`state`、`task_id`、`task_source`、`version`、`version_number`。

<a id="operation-delete"></a>

## 删除符合条件的证书

`DeleteCertificate(ctx context.Context, certificateID string, body DeleteCertificateRequest) (*DeleteCertificateResult, error)`

`DELETE /v1/certificates/{id}` · `delete` · 权限 `delete`。

参数包括 `id` (path，必填)、`Idempotency-Key` (header，必填)。

JSON 请求字段包括 `confirmed`（必填）。

- `200` 请求已处理。响应字段包括 `message`、`operation_id`。

- `202` 返回受理结果或同一幂等请求的操作状态，重放时操作可能已完成。响应字段包括 `certificate_id`、`code`、`error`、`kind`、`message`、`operation_id`、`retry`、`retry_at`、`state`、`task_id`、`task_source`、`version_number`。

## 错误与响应头

HTTP 错误保留状态、服务端错误码、请求编号和可用的操作号。`401` 表示凭据无效，`403` 表示权限或来源受限，`404` 表示资源不可见，`409` 表示状态或幂等冲突。`429` 的 `Retry-After` 与网络断线共用最多两次额外尝试，等待也计入总时限。
