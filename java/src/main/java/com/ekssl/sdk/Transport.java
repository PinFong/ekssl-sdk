package com.ekssl.sdk;

import com.google.gson.Gson;
import com.google.gson.JsonObject;
import com.google.gson.JsonParseException;
import java.io.IOException;
import java.io.InputStream;
import java.io.InterruptedIOException;
import java.io.OutputStream;
import java.net.ProtocolException;
import java.net.SocketTimeoutException;
import java.time.ZonedDateTime;
import java.time.format.DateTimeFormatter;
import java.time.format.DateTimeParseException;
import java.util.Collections;
import java.util.Map;
import java.util.Objects;
import java.util.UUID;
import java.util.concurrent.TimeUnit;
import java.util.concurrent.atomic.AtomicBoolean;
import javax.net.ssl.SSLException;
import okhttp3.Call;
import okhttp3.ConnectionSpec;
import okhttp3.HttpUrl;
import okhttp3.MediaType;
import okhttp3.OkHttpClient;
import okhttp3.Request;
import okhttp3.RequestBody;
import okhttp3.Response;
import okhttp3.ResponseBody;
import okio.BufferedSource;

class Transport {
    public static final String VERSION = "0.1.1";
    static final String DEFAULT_URL = "https://openapi.ekssl.com/v1";
    private static final Gson GSON = new Gson();
    private static final MediaType JSON = MediaType.get("application/json; charset=utf-8");

    private final String apiKey;
    private final HttpUrl base;
    private final OkHttpClient http;
    private final long timeoutMs;

    Transport(String key, String baseUrl, OkHttpClient client, long connectMs, long readMs, long totalMs) {
        if (key == null || key.isEmpty() || key.contains("\n") || key.contains("\r")) {
            throw new IllegalArgumentException("Invalid or missing API key");
        }
        if (connectMs <= 0 || readMs <= 0 || totalMs <= 0) {
            throw new IllegalArgumentException("Timeouts must be positive");
        }
        this.base = HttpUrl.get(baseUrl.endsWith("/") ? baseUrl : baseUrl + "/");
        String host = base.host();
        boolean local = host.equals("localhost") || host.equals("127.0.0.1") || host.equals("::1");
        if ((!base.isHttps() && !local) || !base.username().isEmpty() || !base.password().isEmpty()
                || base.query() != null || base.fragment() != null) {
            throw new IllegalArgumentException("Invalid API base URL");
        }
        this.apiKey = key;
        this.timeoutMs = totalMs;
        OkHttpClient.Builder builder = client == null ? new OkHttpClient.Builder() : client.newBuilder();
        if (client == null && base.isHttps()) {
            builder.connectionSpecs(Collections.singletonList(ConnectionSpec.MODERN_TLS));
        }
        this.http = builder.followRedirects(false).followSslRedirects(false)
                .retryOnConnectionFailure(false).connectTimeout(connectMs, TimeUnit.MILLISECONDS)
                .readTimeout(readMs, TimeUnit.MILLISECONDS).writeTimeout(readMs, TimeUnit.MILLISECONDS)
                .addNetworkInterceptor(chain -> {
                    AtomicBoolean sent = chain.request().tag(AtomicBoolean.class);
                    if (sent != null && !sent.compareAndSet(false, true)) {
                        throw new ProtocolException("Unexpected automatic HTTP replay");
                    }
                    return chain.proceed(chain.request());
                }).build();
    }

    protected static String version(long number) {
        if (number < 1) throw new IllegalArgumentException("Version must be positive");
        return "v" + number;
    }

    protected HttpUrl url(String path, Map<String, ?> query, String... parameters) {
        HttpUrl.Builder url = base.newBuilder();
        int i = 0;
        for (String part : path.substring(1).split("/")) {
            if (part.startsWith("{")) {
                part = Objects.requireNonNull(parameters[i++], "path parameter");
                if (part.isEmpty() || part.equals(".") || part.equals("..") || part.matches(".*[/\\\\?#\\r\\n].*")) {
                    throw new IllegalArgumentException("Invalid path parameter");
                }
            }
            url.addPathSegment(part);
        }
        if (query != null) {
            query.forEach((name, value) -> {
                if (value != null) url.addQueryParameter(name, value.toString());
            });
        }
        return url.build();
    }

    protected ApiResponse json(String method, HttpUrl url, Map<String, ?> body, String key) throws IOException {
        String id = "";
        RequestBody payload = null;
        if (body != null) {
            id = key == null ? UUID.randomUUID().toString() : key;
            if (!id.matches("[A-Za-z0-9_.:-]{16,100}")) throw new IllegalArgumentException("Invalid Idempotency-Key");
            payload = RequestBody.create(GSON.toJson(body), JSON);
        } else if (method.equals("POST")) {
            payload = RequestBody.create(new byte[0], null);
        }
        Request.Builder req = new Request.Builder().url(url).method(method, payload).header("Accept", "application/json");
        final String idem = id;
        if (!id.isEmpty()) req.header("Idempotency-Key", id);
        return execute(req, id, (response, attempt) -> {
            ResponseBody bodyToRead = requireBody(response);
            String json;
            try {
                json = bodyToRead.string();
            } catch (ProtocolException e) {
                // A broken HTTP body may follow a write that the server already accepted.
                throw new IOException("Incomplete EKSSL JSON response", e);
            }
            try {
                JsonObject obj = GSON.fromJson(json, JsonObject.class);
                if (obj == null) throw new ProtocolException("Expected a JSON object");
                return new ApiResponse(response, obj, idem);
            } catch (JsonParseException e) {
                throw new ProtocolException("Invalid EKSSL JSON");
            }
        });
    }

    protected Download download(String method, HttpUrl url, String etag, OutputStream target,
                                boolean latest) throws IOException {
        boolean head = method.equals("HEAD");
        if (!head) Objects.requireNonNull(target, "download target");
        Request.Builder req = new Request.Builder().url(url).method(method, null).header("Accept", "application/zip");
        if (etag != null && !etag.isEmpty()) req.header("If-None-Match", etag);
        return execute(req, "", (response, attempt) -> {
            if (response.code() != 200 && !(latest && response.code() == 304 && etag != null && !etag.isEmpty())) {
                throw new ProtocolException("Unexpected download status " + response.code());
            }
            Download meta = new Download(response, 0, latest);
            if (meta.notModified || head) return meta;
            ResponseBody body = requireBody(response);
            MediaType type = body.contentType();
            if (type == null || !type.type().equals("application") || !type.subtype().equals("zip")) {
                throw new ProtocolException("Expected application/zip");
            }
            long expected = body.contentLength();
            String declared = response.header("Content-Length");
            if (declared != null) {
                long length;
                try {
                    length = Long.parseLong(declared);
                } catch (NumberFormatException e) {
                    throw new ProtocolException("Invalid ZIP Content-Length");
                }
                if (length < 0 || (expected >= 0 && expected != length)) {
                    throw new ProtocolException("Inconsistent ZIP Content-Length");
                }
                expected = length;
            }
            long written = 0;
            byte[] buffer = new byte[32768];
            InputStream input = body.byteStream();
            int n;
            while ((n = input.read(buffer)) != -1) {
                attempt.checkActive();
                // A failed OutputStream.write may already have changed the caller's target.
                attempt.targetTouched = true;
                target.write(buffer, 0, n);
                written += n;
            }
            if (expected >= 0 && written != expected) throw new IOException("Truncated ZIP");
            return new Download(response, written, latest);
        });
    }

    private static final class Attempt {
        final long end;
        boolean targetTouched;

        Attempt(long end) { this.end = end; }

        void checkActive() throws InterruptedIOException {
            if (Thread.currentThread().isInterrupted()) throw new InterruptedIOException("Interrupted");
            if (end - System.nanoTime() <= 0) throw new InterruptedIOException("Call deadline exceeded");
        }
    }

    private interface Read<T> { T receive(Response response, Attempt attempt) throws IOException; }

    private <T> T execute(Request.Builder req, String key, Read<T> reader) throws IOException {
        req.header("Authorization", "Bearer " + apiKey).header("User-Agent", "ekssl-sdk-java/" + VERSION)
                .header("Accept-Encoding", "identity");
        long end = System.nanoTime() + TimeUnit.MILLISECONDS.toNanos(timeoutMs);
        for (int attempt = 0; attempt < 3; attempt++) {
            if (Thread.currentThread().isInterrupted()) throw new RequestException("Interrupted", key, null);
            long remaining = end - System.nanoTime();
            if (remaining <= 0) throw new RequestException("Call deadline exceeded", key, null);
            Call call = http.newCall(req.tag(AtomicBoolean.class, new AtomicBoolean()).build());
            call.timeout().timeout(remaining, TimeUnit.NANOSECONDS);
            long wait;
            Attempt current = new Attempt(end);
            try (Response response = call.execute()) {
                if (response.isSuccessful() || (response.code() == 304 && "application/zip".equals(call.request().header("Accept")))) {
                    current.checkActive();
                    T result = reader.receive(response, current);
                    current.checkActive();
                    return result;
                }
                ApiException error = new ApiException(response, errorBody(response), key);
                if (response.code() != 429 || !error.operationId.isEmpty() || attempt == 2) throw error;
                wait = retryAfter(error.retryAfter);
                if (wait < 0 || !fits(end, wait)) throw error;
            } catch (ApiException e) {
                throw e;
            } catch (IOException e) {
                wait = 200L << attempt;
                if (current.targetTouched || attempt == 2 || e instanceof SSLException || e instanceof ProtocolException
                        || (e instanceof InterruptedIOException && !(e instanceof SocketTimeoutException))
                        || !fits(end, wait)) throw new RequestException(e.getMessage(), key, e);
            }
            try {
                Thread.sleep(wait);
            } catch (InterruptedException e) {
                Thread.currentThread().interrupt();
                throw new RequestException("Interrupted", key, e);
            }
        }
        throw new AssertionError();
    }

    private static boolean fits(long end, long ms) {
        return TimeUnit.MILLISECONDS.toNanos(ms) < end - System.nanoTime();
    }

    private static ResponseBody requireBody(Response response) throws IOException {
        if (response.body() == null) throw new ProtocolException("Missing response body");
        return response.body();
    }

    private static JsonObject errorBody(Response response) {
        try {
            BufferedSource source = requireBody(response).source();
            if (!source.request(131073)) {
                JsonObject value = GSON.fromJson(source.readUtf8(), JsonObject.class);
                if (value != null) return value;
            }
        } catch (IOException | JsonParseException ignored) {
            // The HTTP status and headers also describe non-JSON proxy errors.
        }
        return new JsonObject();
    }

    private static long retryAfter(String raw) {
        try {
            if (raw.matches("[0-9]+")) return Math.multiplyExact(Long.parseLong(raw), 1000L);
            return Math.max(0L, ZonedDateTime.parse(raw, DateTimeFormatter.RFC_1123_DATE_TIME)
                    .toInstant().toEpochMilli() - System.currentTimeMillis());
        } catch (ArithmeticException | NumberFormatException | DateTimeParseException e) {
            return -1;
        }
    }
}
