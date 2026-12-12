<?php
declare(strict_types=1);

namespace Ekssl\Sdk;

final class ApiException extends RequestException
{
    public int $status;
    public string $errorCode;
    public string $requestId;
    public string $operationId;
    public string $retryAfter;
    public string $location;

    public function __construct(int $status, array $data, array $headers, string $key)
    {
        parent::__construct((string) ($data['error'] ?? "HTTP $status"), $key);
        $this->status = $status;
        $this->errorCode = (string) ($data['code'] ?? '');
        $this->requestId = (string) ($headers['x-request-id'] ?? $data['request_id'] ?? '');
        $this->operationId = (string) ($data['operation_id'] ?? '');
        $this->retryAfter = $headers['retry-after'] ?? '';
        $this->location = $headers['location'] ?? '';
    }
}
