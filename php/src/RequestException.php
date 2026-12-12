<?php
declare(strict_types=1);

namespace Ekssl\Sdk;

class RequestException extends \RuntimeException
{
    public string $idempotencyKey;

    public function __construct(string $message, string $key = '', ?\Throwable $previous = null)
    {
        parent::__construct($message, 0, $previous);
        $this->idempotencyKey = $key;
    }
}
