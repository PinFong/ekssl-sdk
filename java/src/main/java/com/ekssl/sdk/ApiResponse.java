package com.ekssl.sdk;

import com.google.gson.JsonObject;
import okhttp3.Response;

/** A completed JSON response. All server fields remain accessible via data. */
public final class ApiResponse {
    public final JsonObject data;
    public final int status;
    public final String requestId, location, idempotencyKey;

    ApiResponse(Response response, JsonObject data, String key) {
        this.data = data;
        this.status = response.code();
        this.requestId = response.header("X-Request-ID", "");
        this.location = response.header("Location", "");
        this.idempotencyKey = key;
    }
}
