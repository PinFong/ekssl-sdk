"""Apply the remaining call budget to each socket operation on pooled connections."""
import time
from contextlib import contextmanager
from contextvars import ContextVar

import httpcore
import httpx

_deadline = ContextVar("ekssl_network_deadline", default=None)


def _remaining(timeout):
    end = _deadline.get()
    if end is None:
        return timeout
    left = end - time.monotonic()
    if left <= 0:
        raise httpcore.ReadTimeout("Call deadline exceeded")
    return left if timeout is None else min(left, timeout)


class _Stream(httpcore.NetworkStream):
    def __init__(self, stream):
        self.stream = stream

    def read(self, max_bytes, timeout=None):
        return self.stream.read(max_bytes, _remaining(timeout))

    def write(self, buffer, timeout=None):
        return self.stream.write(buffer, _remaining(timeout))

    def start_tls(self, ssl_context, server_hostname=None, timeout=None):
        return _Stream(self.stream.start_tls(ssl_context, server_hostname, _remaining(timeout)))

    def get_extra_info(self, info):
        return self.stream.get_extra_info(info)

    def close(self):
        self.stream.close()


class _Backend(httpcore.SyncBackend):
    def connect_tcp(self, host, port, timeout=None, local_address=None, socket_options=None):
        stream = super().connect_tcp(host, port, _remaining(timeout), local_address, socket_options)
        return _Stream(stream)


@contextmanager
def _network_budget(end):
    token = _deadline.set(end)
    try:
        yield
    except httpcore.TimeoutException as exc:
        raise httpx.TimeoutException(str(exc)) from exc
    except httpcore.NetworkError as exc:
        raise httpx.NetworkError(str(exc)) from exc
    except httpcore.ProtocolError as exc:
        raise httpx.RemoteProtocolError(str(exc)) from exc
    finally:
        _deadline.reset(token)


class _Body(httpx.SyncByteStream):
    def __init__(self, response, end):
        self.response = response
        self.end = end

    def __iter__(self):
        chunks = iter(self.response.iter_stream())
        while True:
            with _network_budget(self.end):
                chunk = next(chunks, None)
            if chunk is None:
                return
            yield chunk

    def close(self):
        self.response.close()


class DeadlineTransport(httpx.BaseTransport):
    def __init__(self, tls):
        self.pool = httpcore.ConnectionPool(ssl_context=tls, network_backend=_Backend(),
                                            max_connections=100, max_keepalive_connections=20)

    def handle_request(self, request):
        end = request.extensions["ekssl_deadline"]
        url = httpcore.URL(scheme=request.url.raw_scheme, host=request.url.raw_host,
                           port=request.url.port, target=request.url.raw_path)
        req = httpcore.Request(method=request.method, url=url, headers=request.headers.raw,
                               content=request.stream, extensions=request.extensions)
        with _network_budget(end):
            response = self.pool.handle_request(req)
        return httpx.Response(response.status, headers=response.headers, stream=_Body(response, end),
                              extensions=response.extensions)

    def close(self):
        self.pool.close()
