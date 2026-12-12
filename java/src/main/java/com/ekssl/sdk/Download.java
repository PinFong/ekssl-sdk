package com.ekssl.sdk;

import java.net.ProtocolException;
import okhttp3.Response;

/** Metadata returned after the body has been written, or after a HEAD/304 response. */
public final class Download {
    public final boolean notModified;
    public final String etag, version, versionScheme, requestId;
    public final long bytesWritten;

    Download(Response response, long count, boolean latest) throws ProtocolException {
        this.notModified = response.code() == 304;
        this.etag = response.header("ETag", "");
        this.version = response.header("X-Certificate-Version", "");
        this.versionScheme = response.header("X-Certificate-Version-Scheme", "");
        this.requestId = response.header("X-Request-ID", "");
        this.bytesWritten = count;
        if (latest && (etag.isEmpty() || version.isEmpty() || versionScheme.isEmpty())) {
            throw new ProtocolException("Missing certificate version headers");
        }
    }
}
