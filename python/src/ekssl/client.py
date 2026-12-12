"""Generated from the EKSSL OpenAPI specification."""
from typing import Any, BinaryIO, Mapping, Optional

from .transport import Download, Response, Transport, _segment, _version


class Client(Transport):
    def get_capabilities(self) -> Response:
        """查询 CA 和产品能力。"""
        return self._request("GET", "/capabilities")

    def list_certificates(self, *, q: Optional[str] = None, status: Optional[str] = None, ca: Optional[str] = None, project_id: Optional[str] = None, limit: Optional[int] = None, offset: Optional[int] = None) -> Response:
        """分页查询证书。"""
        return self._request("GET", "/certificates", query={k: v for k, v in {"q": q, "status": status, "ca": ca, "project_id": project_id, "limit": limit, "offset": offset}.items() if v is not None})

    def get_certificate(self, certificate_id: str) -> Response:
        """查看证书及其操作条件。"""
        return self._request("GET", f"/certificates/{_segment(certificate_id)}")

    def list_versions(self, certificate_id: str) -> Response:
        """查看版本历史。"""
        return self._request("GET", f"/certificates/{_segment(certificate_id)}/versions")

    def create_draft(self, body: Mapping[str, Any], *, idempotency_key: Optional[str] = None) -> Response:
        """创建证书草稿。"""
        return self._request("POST", "/certificates", body=body, key=idempotency_key)

    def update_draft(self, certificate_id: str, body: Mapping[str, Any], *, idempotency_key: Optional[str] = None) -> Response:
        """保存草稿。"""
        return self._request("PUT", f"/certificates/{_segment(certificate_id)}/draft", body=body, key=idempotency_key)

    def abandon_draft(self, certificate_id: str, body: Mapping[str, Any], *, idempotency_key: Optional[str] = None) -> Response:
        """放弃明确失败的申请。"""
        return self._request("POST", f"/certificates/{_segment(certificate_id)}/abandon", body=body, key=idempotency_key)

    def check_validation(self, certificate_id: str) -> Response:
        """检查 DNS、HTTP 和 CAA。"""
        return self._request("POST", f"/certificates/{_segment(certificate_id)}/check")

    def issue_certificate(self, certificate_id: str, body: Mapping[str, Any], *, idempotency_key: Optional[str] = None) -> Response:
        """提交首次签发。"""
        return self._request("POST", f"/certificates/{_segment(certificate_id)}/issue", body=body, key=idempotency_key)

    def renew_certificate(self, certificate_id: str, body: Mapping[str, Any], *, idempotency_key: Optional[str] = None) -> Response:
        """续签原证书。"""
        return self._request("POST", f"/certificates/{_segment(certificate_id)}/renew", body=body, key=idempotency_key)

    def get_operation(self, operation_id: str) -> Response:
        """按操作号查结果。"""
        return self._request("GET", f"/operations/{_segment(operation_id)}")

    def list_deliverable_certificates(self, *, limit: Optional[int] = None, offset: Optional[int] = None) -> Response:
        """列出可拉取的证书。"""
        return self._request("GET", "/delivery/certificates", query={k: v for k, v in {"limit": limit, "offset": offset}.items() if v is not None})

    def download_latest(self, certificate_id: str, target: BinaryIO, *, etag: Optional[str] = None) -> Download:
        """下载最新 PEM。"""
        return self._request("GET", f"/certificates/{_segment(certificate_id)}/latest.zip", target=target, etag=etag, mode="latest")

    def head_latest(self, certificate_id: str, *, etag: Optional[str] = None) -> Download:
        """检查最新版本。"""
        return self._request("HEAD", f"/certificates/{_segment(certificate_id)}/latest.zip", etag=etag, mode="head")

    def download_version(self, certificate_id: str, version: int, target: BinaryIO, *, format: Optional[str] = None) -> Download:
        """下载指定版本。"""
        return self._request("GET", f"/certificates/{_segment(certificate_id)}/versions/{_version(version)}/download", target=target, query={k: v for k, v in {"format": format}.items() if v is not None}, mode="download")

    def revoke_version(self, certificate_id: str, version: int, body: Mapping[str, Any], *, idempotency_key: Optional[str] = None) -> Response:
        """吊销指定版本。"""
        return self._request("POST", f"/certificates/{_segment(certificate_id)}/versions/{_version(version)}/revoke", body=body, key=idempotency_key)

    def delete_certificate(self, certificate_id: str, body: Mapping[str, Any], *, idempotency_key: Optional[str] = None) -> Response:
        """删除符合条件的证书。"""
        return self._request("DELETE", f"/certificates/{_segment(certificate_id)}", body=body, key=idempotency_key)
