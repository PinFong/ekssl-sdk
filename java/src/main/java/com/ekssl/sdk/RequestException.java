package com.ekssl.sdk;

import java.io.IOException;

/** A transport or response failure. A write may be reconciled using its idempotency key. */
public class RequestException extends IOException {
    public final String idempotencyKey;
    RequestException(String message, String key, Throwable cause) {
        super(message, cause);
        this.idempotencyKey = key;
    }
}
