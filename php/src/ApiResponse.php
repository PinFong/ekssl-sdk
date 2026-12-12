<?php
declare(strict_types=1);

namespace Ekssl\Sdk;

final class ApiResponse
{
    public int $status;
    public array $data;
    public string $requestId;
    public string $location;
    public string $idempotencyKey;

    public function __construct(int $status, array $data, array $headers, string $key)
    {
        $this->status = $status;
        $this->data = $data;
        $this->requestId = $headers['x-request-id'] ?? '';
        $this->location = $headers['location'] ?? '';
        $this->idempotencyKey = $key;
    }
}
