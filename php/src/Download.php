<?php
declare(strict_types=1);

namespace Ekssl\Sdk;

final class Download
{
    public bool $notModified;
    public string $etag;
    public string $version;
    public string $versionScheme;
    public int $bytesWritten;
    public string $requestId;

    public function __construct(int $status, array $headers, int $count)
    {
        $this->notModified = $status === 304;
        $this->etag = $headers['etag'] ?? '';
        $this->version = $headers['x-certificate-version'] ?? '';
        $this->versionScheme = $headers['x-certificate-version-scheme'] ?? '';
        $this->bytesWritten = $count;
        $this->requestId = $headers['x-request-id'] ?? '';
    }
}
