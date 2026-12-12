"""Shared synchronous HTTP transport. The application owns each download target."""
import json
import math
import os
import re
import ssl
import time
import uuid
from dataclasses import dataclass
from datetime import timezone
from email.utils import parsedate_to_datetime
from typing import Any, BinaryIO, Dict, Optional
from urllib.parse import quote, urlsplit

import httpx

from ._deadline import DeadlineTransport

VERSION = "0.1.1"
DEFAULT_BASE_URL = "https://openapi.ekssl.com/v1"


@dataclass(frozen=True)
class Response:
    data: Dict[str, Any]
    status: int
    request_id: str
    location: str
    idempotency_key: str


@dataclass(frozen=True)
class Download:
    not_modified: bool
    etag: str
    version: str
    version_scheme: str
    bytes_written: int
    request_id: str


class RequestError(Exception):
    def __init__(self, message: str, idempotency_key: str = "") -> None:
        super().__init__(message)
        self.idempotency_key = idempotency_key


class APIError(RequestError):
    def __init__(self, response: httpx.Response, data: dict, key: str) -> None:
        super().__init__(str(data.get("error") or "HTTP {}".format(response.status_code)), key)
        self.status = response.status_code
        self.code = data.get("code", "")
        self.request_id = response.headers.get("x-request-id", "") or data.get("request_id", "")
        self.retry_after = response.headers.get("retry-after", "")
        self.operation_id = data.get("operation_id", "")
        self.location = response.headers.get("location", "")


def _retry_after(value: str) -> Optional[float]:
    if value.isascii() and value.isdigit():
        return float(value)
    try:
        stamp = parsedate_to_datetime(value)
        if stamp.tzinfo is None:
            stamp = stamp.replace(tzinfo=timezone.utc)
        return max(0.0, stamp.timestamp() - time.time())
    except (TypeError, ValueError, OverflowError):
        return None


def _segment(value: str) -> str:
    if not isinstance(value, str) or not value or value in (".", "..") or any(c in value for c in "/\\?#\r\n"):
        raise ValueError("invalid path parameter")
    return quote(value, safe="")


def _version(number: int) -> str:
    if type(number) is not int or number < 1:
        raise ValueError("version must be a positive integer")
    return "v{}".format(number)


class Transport:
    def __init__(self, api_key: Optional[str] = None, *, base_url: str = DEFAULT_BASE_URL,
                 transport: Optional[httpx.BaseTransport] = None, connect_timeout: float = 5,
                 read_timeout: float = 65, timeout: float = 90,
                 ca_file: Optional[str] = None) -> None:
        self._key = api_key or os.environ.get("EKSSL_API_KEY", "")
        if not self._key or "\r" in self._key or "\n" in self._key:
            raise ValueError("invalid or missing API key")
        url = urlsplit(base_url)
        local = url.scheme == "http" and url.hostname in ("localhost", "127.0.0.1", "::1")
        if not url.hostname or url.username is not None or url.password is not None or url.query or url.fragment or (url.scheme != "https" and not local):
            raise ValueError("invalid API base URL")
        if not all(math.isfinite(v) and v > 0 for v in (connect_timeout, read_timeout, timeout)):
            raise ValueError("timeouts must be finite and positive")
        self._base = base_url.rstrip("/")
        self._connect, self._read, self._total = connect_timeout, read_timeout, timeout
        if transport is None:
            tls = ssl.create_default_context(cafile=ca_file)
            tls.minimum_version = ssl.TLSVersion.TLSv1_2
            transport = DeadlineTransport(tls)
        elif ca_file is not None:
            raise ValueError("ca_file cannot be combined with a custom transport")
        self._http = httpx.Client(transport=transport, follow_redirects=False)

    def __enter__(self):
        return self

    def __exit__(self, *exc):
        self.close()

    def close(self) -> None:
        self._http.close()

    def _request(self, method: str, path: str, *, query=None, body=None,
                 key: Optional[str] = None, mode: str = "", etag: Optional[str] = None,
                 target: Optional[BinaryIO] = None):
        if mode in ("latest", "download") and not callable(getattr(target, "write", None)):
            raise TypeError("download needs a writable binary target")
        headers = {"Authorization": "Bearer " + self._key, "User-Agent": "ekssl-sdk-python/" + VERSION,
                   "Accept": "application/zip" if mode else "application/json", "Accept-Encoding": "identity"}
        payload = None
        if body is not None:
            key = key if key is not None else uuid.uuid4().hex
            if not re.fullmatch(r"[A-Za-z0-9_.:-]{16,100}", key):
                raise ValueError("invalid Idempotency-Key")
            headers.update({"Idempotency-Key": key, "Content-Type": "application/json"})
            payload = json.dumps(dict(body), allow_nan=False, separators=(",", ":")).encode()
        if etag:
            headers["If-None-Match"] = etag
        deadline = time.monotonic() + self._total
        for attempt in range(3):
            remaining = deadline - time.monotonic()
            if remaining <= 0:
                raise RequestError("call deadline exceeded", key or "")
            timeout = httpx.Timeout(min(self._read, remaining), connect=min(self._connect, remaining))
            writing = False
            rate_error = None
            try:
                with self._http.stream(method, self._base + path, params=query, content=payload,
                                       headers=headers, timeout=timeout, extensions={"ekssl_deadline": deadline}) as response:
                    # An injected transport may ignore the deadline during a blocking call.
                    if response.is_success or response.status_code == 304:
                        _check_deadline(deadline, key)
                    if response.status_code == 304 and mode in ("latest", "head") and etag:
                        return _download_result(response, mode, 0)
                    if not response.is_success:
                        error = APIError(response, _error_body(response, deadline), key or "")
                        if response.status_code != 429 or error.operation_id:
                            raise error
                        delay = _retry_after(error.retry_after)
                        if delay is None or attempt == 2 or delay >= deadline - time.monotonic():
                            raise error
                        rate_error = error
                    elif mode:
                        if response.status_code != 200:
                            raise RequestError("unexpected download status")
                        if mode == "head":
                            return _download_result(response, mode, 0)
                        if response.headers.get("content-type", "").split(";")[0].strip().lower() != "application/zip":
                            raise RequestError("expected application/zip")
                        _download_result(response, mode, 0)
                        length = response.headers.get("content-length")
                        if length is not None and not (length.isascii() and length.isdigit()):
                            raise RequestError("invalid ZIP content length")
                        written = 0
                        chunks = response.iter_bytes() if response.is_stream_consumed else response.iter_raw()
                        for chunk in chunks:
                            _check_deadline(deadline, key)
                            writing = True
                            written += _write_all(target, chunk)
                        if length is not None and str(written) != (length.lstrip("0") or "0"):
                            raise RequestError("truncated ZIP response")
                        _check_deadline(deadline, key)
                        return _download_result(response, mode, written)
                    else:
                        data = bytearray()
                        for chunk in response.iter_bytes():
                            _check_deadline(deadline, key)
                            data.extend(chunk)
                        _check_deadline(deadline, key)
                        try:
                            obj = json.loads(data)
                            if not isinstance(obj, dict):
                                raise ValueError("expected a JSON object")
                        except (ValueError, UnicodeError) as exc:
                            raise RequestError("invalid EKSSL JSON", key or "") from exc
                        request_id = response.headers.get("x-request-id") or obj.get("request_id", "")
                        return Response(obj, response.status_code, request_id,
                                        response.headers.get("location", ""), key or "")
            except (httpx.NetworkError, httpx.TimeoutException, httpx.RemoteProtocolError) as exc:
                delay = 0.2 * (2 ** attempt)
                cause = exc
                seen = set()
                while cause is not None and id(cause) not in seen:
                    if isinstance(cause, ssl.SSLCertVerificationError):
                        raise RequestError("TLS verification failed", key or "") from exc
                    seen.add(id(cause))
                    cause = cause.__cause__ or cause.__context__
                if writing or attempt == 2 or delay >= deadline - time.monotonic():
                    raise RequestError(str(exc), key or "") from exc
            except httpx.RequestError as exc:
                raise RequestError(str(exc), key or "") from exc
            if rate_error is not None and delay >= deadline - time.monotonic():
                raise rate_error
            time.sleep(delay)
        raise AssertionError("unreachable")


def _check_deadline(deadline, key):
    if time.monotonic() >= deadline:
        raise RequestError("call deadline exceeded", key or "")


def _write_all(target, chunk):
    view = memoryview(chunk)
    while view:
        count = target.write(view)
        if not isinstance(count, int) or isinstance(count, bool) or count <= 0 or count > len(view):
            raise OSError("incomplete target write")
        view = view[count:]
    return len(chunk)


def _error_body(response, deadline):
    # The HTTP status and header request ID remain useful even if the body is lost.
    if time.monotonic() >= deadline:
        return {}
    data = bytearray()
    try:
        for chunk in response.iter_bytes():
            if time.monotonic() >= deadline or len(data) + len(chunk) > 131072:
                return {}
            data.extend(chunk)
        obj = json.loads(data)
        return obj if isinstance(obj, dict) else {}
    except (ValueError, UnicodeError, httpx.RequestError):
        return {}


def _download_result(response, mode, count):
    h = response.headers
    etag, version, scheme = (h.get(k, "") for k in ("etag", "x-certificate-version", "x-certificate-version-scheme"))
    if mode != "download" and not all((etag, version, scheme)):
        raise RequestError("missing certificate version headers")
    return Download(response.status_code == 304, etag, version, scheme, count, h.get("x-request-id", ""))
