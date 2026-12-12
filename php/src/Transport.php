<?php
declare(strict_types=1);

namespace Ekssl\Sdk;

class Transport
{
    public const VERSION = '0.1.1';
    public const DEFAULT_BASE_URL = 'https://openapi.ekssl.com/v1';

    private $handle;
    private string $key;
    private string $base;
    private array $curlOptions;
    private float $connect;
    private float $read;
    private float $total;

    public function __construct(?string $apiKey = null, string $baseUrl = self::DEFAULT_BASE_URL,
                                array $curlOptions = [], float $connectTimeout = 5, float $readTimeout = 65,
                                float $timeout = 90)
    {
        $this->key = $apiKey ?? (string) getenv('EKSSL_API_KEY');
        if ($this->key === '' || strpbrk($this->key, "\r\n\0") !== false) {
            throw new \InvalidArgumentException('Invalid or missing API key');
        }
        $parts = parse_url($baseUrl);
        $host = $parts['host'] ?? '';
        $scheme = $parts['scheme'] ?? '';
        $local = $scheme === 'http' && in_array($host, ['localhost', '127.0.0.1', '[::1]'], true);
        if ($host === '' || (!$local && $scheme !== 'https') || isset($parts['user']) || isset($parts['pass'])
            || isset($parts['query']) || isset($parts['fragment'])) {
            throw new \InvalidArgumentException('Invalid API base URL');
        }
        foreach ([$timeout, $connectTimeout, $readTimeout] as $duration) {
            if (!is_finite($duration) || $duration <= 0) {
                throw new \InvalidArgumentException('Timeouts must be finite and positive');
            }
        }
        $this->base = rtrim($baseUrl, '/');
        $this->total = $timeout;
        $this->connect = $connectTimeout;
        $this->read = $readTimeout;
        $this->curlOptions = $curlOptions;
        $this->handle = curl_init();
        if ($this->handle === false) {
            throw new RequestException('Cannot initialize cURL');
        }
    }

    protected static function segment(string $value): string
    {
        if ($value === '' || $value === '.' || $value === '..' || strpbrk($value, "/\\?#\r\n") !== false) {
            throw new \InvalidArgumentException('Invalid path parameter');
        }
        return rawurlencode($value);
    }

    protected static function version(int $number): string
    {
        if ($number < 1) {
            throw new \InvalidArgumentException('Version must be positive');
        }
        return 'v' . $number;
    }

    protected function send(string $method, string $path, array $query = [], ?array $body = null,
                            ?string $key = null, string $mode = '', ?string $etag = null, $target = null)
    {
        if (($mode === 'latest' || $mode === 'download') && (!is_resource($target) || get_resource_type($target) !== 'stream')) {
            throw new \InvalidArgumentException('Download needs a writable stream');
        }
        $url = $this->base . $path;
        if ($query) {
            $url .= '?' . http_build_query($query, '', '&', PHP_QUERY_RFC3986);
        }
        $headers = ['Authorization: Bearer ' . $this->key, 'User-Agent: ekssl-sdk-php/' . self::VERSION,
                    'Accept-Encoding: identity', 'Accept: ' . ($mode === '' ? 'application/json' : 'application/zip')];
        if ($etag !== null && $etag !== '') {
            if (strpbrk($etag, "\r\n\0") !== false) {
                throw new \InvalidArgumentException('Invalid ETag');
            }
            $headers[] = 'If-None-Match: ' . $etag;
        }
        $payload = null;
        if ($body !== null) {
            $key = $key ?? bin2hex(random_bytes(16));
            if (!preg_match('/^[A-Za-z0-9_.:-]{16,100}$/D', $key)) {
                throw new \InvalidArgumentException('Invalid Idempotency-Key');
            }
            $payload = json_encode((object) $body, JSON_THROW_ON_ERROR);
            $headers[] = 'Content-Type: application/json';
            $headers[] = 'Idempotency-Key: ' . $key;
        }
        $key = $key ?? '';
        $end = hrtime(true) / 1e9 + $this->total;
        for ($attempt = 0; $attempt < 3; $attempt++) {
            $remaining = $end - hrtime(true) / 1e9;
            if ($remaining <= 0) {
                throw new RequestException('Call deadline exceeded', $key);
            }
            $status = 0;
            $responseHeaders = [];
            $text = '';
            $written = 0;
            $writing = false;
            $failure = null;
            $header = static function ($curl, string $line) use (&$status, &$responseHeaders): int {
                if (preg_match('~^HTTP/\S+\s+(\d{3})~i', $line, $m)) {
                    $status = (int) $m[1];
                    $responseHeaders = [];
                } elseif (strpos($line, ':') !== false) {
                    [$name, $value] = explode(':', $line, 2);
                    $responseHeaders[strtolower(trim($name))] = trim($value);
                }
                return strlen($line);
            };
            $write = static function ($curl, string $bytes) use ($mode, $target, &$status, &$responseHeaders,
                                                                  &$text, &$written, &$writing, &$failure): int {
                $size = strlen($bytes);
                if ($mode !== '' && $status >= 200 && $status < 300) {
                    if ($mode === 'head') return $size;
                    if (!$writing && ($status !== 200 || !self::isZip($responseHeaders)
                        || ($mode === 'latest' && !self::hasVersion($responseHeaders)))) {
                        $failure = new RequestException('Invalid ZIP response headers');
                        return 0;
                    }
                    $writing = true;
                    try {
                        for ($offset = 0; $offset < $size; $offset += $n) {
                            $n = fwrite($target, $offset === 0 ? $bytes : substr($bytes, $offset));
                            if ($n === false || $n <= 0) throw new RequestException('Incomplete target write');
                            $written += $n;
                        }
                    } catch (\Throwable $error) {
                        $failure = $error;
                        return 0;
                    }
                } elseif ($status >= 300 && strlen($text) + $size > 131072) {
                    // Stop oversized error bodies. The status and headers remain authoritative.
                    $text = '';
                    return 0;
                } else {
                    $text .= $bytes;
                }
                return $size;
            };
            $opts = $this->curlOptions;
            if ($payload !== null) $opts[CURLOPT_POSTFIELDS] = $payload;
            $opts = array_replace($opts, [
                CURLOPT_URL => $url, CURLOPT_CUSTOMREQUEST => $method, CURLOPT_NOBODY => $method === 'HEAD',
                CURLOPT_HTTPHEADER => $headers, CURLOPT_FOLLOWLOCATION => false, CURLOPT_FAILONERROR => false,
                CURLOPT_SSLVERSION => CURL_SSLVERSION_TLSv1_2, CURLOPT_SSL_VERIFYPEER => true, CURLOPT_SSL_VERIFYHOST => 2,
                CURLOPT_CONNECTTIMEOUT_MS => max(1, (int) ceil(1000 * min($this->connect, $remaining))),
                CURLOPT_TIMEOUT_MS => max(1, (int) ceil(1000 * $remaining)),
                CURLOPT_LOW_SPEED_LIMIT => 1, CURLOPT_LOW_SPEED_TIME => max(1, (int) ceil($this->read)),
                CURLOPT_HEADERFUNCTION => $header, CURLOPT_WRITEFUNCTION => $write
            ]);
            try {
                if (!curl_setopt_array($this->handle, $opts)) throw new RequestException('Invalid cURL options', $key);
                $ok = curl_exec($this->handle);
                $errno = curl_errno($this->handle);
                $message = curl_error($this->handle);
            } finally {
                // Drop callbacks and their captured streams without discarding pooled connections.
                curl_reset($this->handle);
            }
            if ($failure !== null) throw $failure;
            if ($status >= 300 && $status !== 304) {
                // A truncated error body must not replay a rejected write.
                $data = json_decode($text, true);
                $error = new ApiException($status, is_array($data) ? $data : [], $responseHeaders, $key);
                if ($status !== 429 || $attempt === 2 || $error->operationId !== '') throw $error;
                $delay = self::retryAfter($error->retryAfter);
                if ($delay === null || $delay >= $end - hrtime(true) / 1e9) throw $error;
            } elseif ($ok === false) {
                $delay = 0.2 * (1 << $attempt);
                if ($writing || $attempt === 2 || !in_array($errno, [6, 7, 18, 28, 52, 55, 56, 92], true)
                    || $delay >= $end - hrtime(true) / 1e9) {
                    throw new RequestException($message, $key);
                }
            } elseif ($status === 304 && in_array($mode, ['latest', 'head'], true) && $etag !== null && $etag !== '') {
                if (!self::hasVersion($responseHeaders)) throw new RequestException('Missing certificate version headers');
                return new Download($status, $responseHeaders, 0);
            } elseif ($status < 200 || $status >= 300) {
                $data = json_decode($text, true);
                throw new ApiException($status, is_array($data) ? $data : [], $responseHeaders, $key);
            } elseif ($mode !== '') {
                if ($status !== 200 || ($mode !== 'download' && !self::hasVersion($responseHeaders))) {
                    throw new RequestException('Invalid ZIP response');
                }
                $length = $responseHeaders['content-length'] ?? null;
                if ($mode !== 'head' && (!self::isZip($responseHeaders)
                    || ($length !== null && (!preg_match('/^[0-9]+$/D', $length) || $written !== (int) $length)))) {
                    throw new RequestException('Invalid or truncated ZIP response');
                }
                return new Download($status, $responseHeaders, $written);
            } else {
                $data = json_decode($text, true);
                if (!is_array($data) || substr(ltrim($text), 0, 1) !== '{') throw new RequestException('Invalid EKSSL JSON', $key);
                return new ApiResponse($status, $data, $responseHeaders, $key);
            }
            usleep((int) ceil($delay * 1e6));
        }
        throw new \LogicException('Unreachable');
    }

    private static function isZip(array $headers): bool
    {
        return strtolower(trim(explode(';', $headers['content-type'] ?? '', 2)[0])) === 'application/zip';
    }

    private static function hasVersion(array $headers): bool
    {
        foreach (['etag', 'x-certificate-version', 'x-certificate-version-scheme'] as $name) {
            if (($headers[$name] ?? '') === '') return false;
        }
        return true;
    }

    private static function retryAfter(string $raw): ?float
    {
        if (preg_match('/^[0-9]+$/D', $raw)) return (float) $raw;
        $format = 'D, d M Y H:i:s \G\M\T';
        $date = \DateTimeImmutable::createFromFormat($format, $raw, new \DateTimeZone('GMT'));
        if ($date === false || $date->format($format) !== $raw) return null;
        return max(0.0, $date->getTimestamp() - microtime(true));
    }
}
