package com.ekssl.sdk;

import com.google.gson.JsonObject;
import okhttp3.Response;

public final class ApiException extends RequestException {
    public final int status;
    public final String code, requestId, retryAfter, operationId, location;

    ApiException(Response response, JsonObject data, String key) {
        super(field(data, "error", "HTTP " + response.code()), key, null);
        status = response.code();
        code = field(data, "code", "");
        requestId = response.header("X-Request-ID", field(data, "request_id", ""));
        retryAfter = response.header("Retry-After", "");
        operationId = field(data, "operation_id", "");
        location = response.header("Location", "");
    }

    private static String field(JsonObject obj, String name, String fallback) {
        return obj.has(name) && obj.get(name).isJsonPrimitive() ? obj.get(name).getAsString() : fallback;
    }
}
