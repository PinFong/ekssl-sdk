<?php
declare(strict_types=1);

namespace Ekssl\Sdk;

// Generated from the EKSSL OpenAPI specification.
final class Client extends Transport
{
    /** 查询 CA 和产品能力。 */
    public function getCapabilities(): ApiResponse
    {
        return $this->send("GET", '/capabilities', [], null, null);
    }

    /** 分页查询证书。 */
    public function listCertificates(array $query = []): ApiResponse
    {
        return $this->send("GET", '/certificates', $query, null, null);
    }

    /** 查看证书及其操作条件。 */
    public function getCertificate(string $certificateId): ApiResponse
    {
        return $this->send("GET", '/certificates/' . self::segment($certificateId), [], null, null);
    }

    /** 查看版本历史。 */
    public function listVersions(string $certificateId): ApiResponse
    {
        return $this->send("GET", '/certificates/' . self::segment($certificateId) . '/versions', [], null, null);
    }

    /** 创建证书草稿。 */
    public function createDraft(array $body, ?string $idempotencyKey = null): ApiResponse
    {
        return $this->send("POST", '/certificates', [], $body, $idempotencyKey);
    }

    /** 保存草稿。 */
    public function updateDraft(string $certificateId, array $body, ?string $idempotencyKey = null): ApiResponse
    {
        return $this->send("PUT", '/certificates/' . self::segment($certificateId) . '/draft', [], $body, $idempotencyKey);
    }

    /** 放弃明确失败的申请。 */
    public function abandonDraft(string $certificateId, array $body, ?string $idempotencyKey = null): ApiResponse
    {
        return $this->send("POST", '/certificates/' . self::segment($certificateId) . '/abandon', [], $body, $idempotencyKey);
    }

    /** 检查 DNS、HTTP 和 CAA。 */
    public function checkValidation(string $certificateId): ApiResponse
    {
        return $this->send("POST", '/certificates/' . self::segment($certificateId) . '/check', [], null, null);
    }

    /** 提交首次签发。 */
    public function issueCertificate(string $certificateId, array $body, ?string $idempotencyKey = null): ApiResponse
    {
        return $this->send("POST", '/certificates/' . self::segment($certificateId) . '/issue', [], $body, $idempotencyKey);
    }

    /** 续签原证书。 */
    public function renewCertificate(string $certificateId, array $body, ?string $idempotencyKey = null): ApiResponse
    {
        return $this->send("POST", '/certificates/' . self::segment($certificateId) . '/renew', [], $body, $idempotencyKey);
    }

    /** 按操作号查结果。 */
    public function getOperation(string $operationId): ApiResponse
    {
        return $this->send("GET", '/operations/' . self::segment($operationId), [], null, null);
    }

    /** 列出可拉取的证书。 */
    public function listDeliverableCertificates(array $query = []): ApiResponse
    {
        return $this->send("GET", '/delivery/certificates', $query, null, null);
    }

    /** 下载最新 PEM。 */
    public function downloadLatest(string $certificateId, $target, ?string $etag = null): Download
    {
        return $this->send("GET", '/certificates/' . self::segment($certificateId) . '/latest.zip', [], null, null, "latest", $etag, $target);
    }

    /** 检查最新版本。 */
    public function headLatest(string $certificateId, ?string $etag = null): Download
    {
        return $this->send("HEAD", '/certificates/' . self::segment($certificateId) . '/latest.zip', [], null, null, "head", $etag, null);
    }

    /** 下载指定版本。 */
    public function downloadVersion(string $certificateId, int $version, $target, ?string $format = null): Download
    {
        return $this->send("GET", '/certificates/' . self::segment($certificateId) . '/versions/' . self::version($version) . '/download', $format === null ? [] : ['format' => $format], null, null, "download", null, $target);
    }

    /** 吊销指定版本。 */
    public function revokeVersion(string $certificateId, int $version, array $body, ?string $idempotencyKey = null): ApiResponse
    {
        return $this->send("POST", '/certificates/' . self::segment($certificateId) . '/versions/' . self::version($version) . '/revoke', [], $body, $idempotencyKey);
    }

    /** 删除符合条件的证书。 */
    public function deleteCertificate(string $certificateId, array $body, ?string $idempotencyKey = null): ApiResponse
    {
        return $this->send("DELETE", '/certificates/' . self::segment($certificateId), [], $body, $idempotencyKey);
    }

}
