// Generated from the EKSSL OpenAPI specification.
package com.ekssl.sdk;

import java.io.IOException;
import java.io.OutputStream;
import java.util.Collections;
import java.util.Map;
import java.util.Objects;
import okhttp3.OkHttpClient;

/** Synchronous client. Share an instance across calls. */
public final class EksslClient extends Transport {
    public EksslClient() { this(System.getenv("EKSSL_API_KEY")); }
    public EksslClient(String key) { this(new Builder(key)); }
    private EksslClient(Builder b) { super(b.key, b.base, b.http, b.connect, b.read, b.total); }

    public static final class Builder {
        private final String key;
        private String base = DEFAULT_URL;
        private OkHttpClient http;
        private long connect = 5000, read = 65000, total = 90000;
        public Builder(String key) { this.key = key; }
        public Builder baseUrl(String url) { base = url; return this; }
        public Builder httpClient(OkHttpClient value) { http = value; return this; }
        public Builder timeoutsMillis(long connectMs, long readMs, long totalMs) {
            connect = connectMs; read = readMs; total = totalMs; return this;
        }
        public EksslClient build() { return new EksslClient(this); }
    }

    /** 查询 CA 和产品能力。 */
    public ApiResponse getCapabilities() throws IOException {
        return json("GET", url("/capabilities", null), null, null);
    }

    /** 分页查询证书。 */
    public ApiResponse listCertificates(Map<String, ?> query) throws IOException {
        return json("GET", url("/certificates", query), null, null);
    }
    public ApiResponse listCertificates() throws IOException {
        return listCertificates(null);
    }

    /** 查看证书及其操作条件。 */
    public ApiResponse getCertificate(String certificateId) throws IOException {
        return json("GET", url("/certificates/{id}", null, certificateId), null, null);
    }

    /** 查看版本历史。 */
    public ApiResponse listVersions(String certificateId) throws IOException {
        return json("GET", url("/certificates/{id}/versions", null, certificateId), null, null);
    }

    /** 创建证书草稿。 */
    public ApiResponse createDraft(Map<String, ?> body, String idempotencyKey) throws IOException {
        return json("POST", url("/certificates", null), Objects.requireNonNull(body, "body"), idempotencyKey);
    }
    public ApiResponse createDraft(Map<String, ?> body) throws IOException {
        return createDraft(body, null);
    }

    /** 保存草稿。 */
    public ApiResponse updateDraft(String certificateId, Map<String, ?> body, String idempotencyKey) throws IOException {
        return json("PUT", url("/certificates/{id}/draft", null, certificateId), Objects.requireNonNull(body, "body"), idempotencyKey);
    }
    public ApiResponse updateDraft(String certificateId, Map<String, ?> body) throws IOException {
        return updateDraft(certificateId, body, null);
    }

    /** 放弃明确失败的申请。 */
    public ApiResponse abandonDraft(String certificateId, Map<String, ?> body, String idempotencyKey) throws IOException {
        return json("POST", url("/certificates/{id}/abandon", null, certificateId), Objects.requireNonNull(body, "body"), idempotencyKey);
    }
    public ApiResponse abandonDraft(String certificateId, Map<String, ?> body) throws IOException {
        return abandonDraft(certificateId, body, null);
    }

    /** 检查 DNS、HTTP 和 CAA。 */
    public ApiResponse checkValidation(String certificateId) throws IOException {
        return json("POST", url("/certificates/{id}/check", null, certificateId), null, null);
    }

    /** 提交首次签发。 */
    public ApiResponse issueCertificate(String certificateId, Map<String, ?> body, String idempotencyKey) throws IOException {
        return json("POST", url("/certificates/{id}/issue", null, certificateId), Objects.requireNonNull(body, "body"), idempotencyKey);
    }
    public ApiResponse issueCertificate(String certificateId, Map<String, ?> body) throws IOException {
        return issueCertificate(certificateId, body, null);
    }

    /** 续签原证书。 */
    public ApiResponse renewCertificate(String certificateId, Map<String, ?> body, String idempotencyKey) throws IOException {
        return json("POST", url("/certificates/{id}/renew", null, certificateId), Objects.requireNonNull(body, "body"), idempotencyKey);
    }
    public ApiResponse renewCertificate(String certificateId, Map<String, ?> body) throws IOException {
        return renewCertificate(certificateId, body, null);
    }

    /** 按操作号查结果。 */
    public ApiResponse getOperation(String operationId) throws IOException {
        return json("GET", url("/operations/{operation}", null, operationId), null, null);
    }

    /** 列出可拉取的证书。 */
    public ApiResponse listDeliverableCertificates(Map<String, ?> query) throws IOException {
        return json("GET", url("/delivery/certificates", query), null, null);
    }
    public ApiResponse listDeliverableCertificates() throws IOException {
        return listDeliverableCertificates(null);
    }

    /** 下载最新 PEM。 */
    public Download downloadLatest(String certificateId, OutputStream target, String etag) throws IOException {
        return download("GET", url("/certificates/{id}/latest.zip", null, certificateId), etag, target, true);
    }
    public Download downloadLatest(String certificateId, OutputStream target) throws IOException {
        return downloadLatest(certificateId, target, null);
    }

    /** 检查最新版本。 */
    public Download headLatest(String certificateId, String etag) throws IOException {
        return download("HEAD", url("/certificates/{id}/latest.zip", null, certificateId), etag, null, true);
    }
    public Download headLatest(String certificateId) throws IOException {
        return headLatest(certificateId, null);
    }

    /** 下载指定版本。 */
    public Download downloadVersion(String certificateId, long version, OutputStream target, String format) throws IOException {
        return download("GET", url("/certificates/{id}/versions/{version}/download", format == null ? null : Collections.singletonMap("format", format), certificateId, version(version)), null, target, false);
    }
    public Download downloadVersion(String certificateId, long version, OutputStream target) throws IOException {
        return downloadVersion(certificateId, version, target, null);
    }

    /** 吊销指定版本。 */
    public ApiResponse revokeVersion(String certificateId, long version, Map<String, ?> body, String idempotencyKey) throws IOException {
        return json("POST", url("/certificates/{id}/versions/{version}/revoke", null, certificateId, version(version)), Objects.requireNonNull(body, "body"), idempotencyKey);
    }
    public ApiResponse revokeVersion(String certificateId, long version, Map<String, ?> body) throws IOException {
        return revokeVersion(certificateId, version, body, null);
    }

    /** 删除符合条件的证书。 */
    public ApiResponse deleteCertificate(String certificateId, Map<String, ?> body, String idempotencyKey) throws IOException {
        return json("DELETE", url("/certificates/{id}", null, certificateId), Objects.requireNonNull(body, "body"), idempotencyKey);
    }
    public ApiResponse deleteCertificate(String certificateId, Map<String, ?> body) throws IOException {
        return deleteCertificate(certificateId, body, null);
    }

}
