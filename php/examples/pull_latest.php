<?php
declare(strict_types=1);

namespace Ekssl\Sdk\Examples;

use InvalidArgumentException;
use RuntimeException;
use Ekssl\Sdk\Client;

function pullLatest(string $id, string $directory, callable $closeTarget): void
{
    if (!preg_match('/^[A-Za-z0-9_-]{1,100}$/D', $id)) throw new InvalidArgumentException('Invalid certificate ID');
    if (!is_dir($directory) && !@mkdir($directory, 0700, true) && !is_dir($directory)) {
        throw new RuntimeException('Cannot create output directory');
    }
    $directory = realpath($directory);
    if ($directory === false) throw new RuntimeException('Cannot resolve output directory');
    $archive = $directory . DIRECTORY_SEPARATOR . $id . '.zip';
    $lock = $archive . '.lock';
    if (!@mkdir($lock, 0700)) {
        throw new RuntimeException('Cannot acquire download lock: ' . $lock);
    }
    try {
        updateArchive($id, $archive, $closeTarget);
    } finally {
        rmdir($lock);
    }
}

function updateArchive(string $id, string $archive, callable $closeTarget): void
{
    $directory = dirname($archive);
    $base = rtrim(getenv('EKSSL_BASE_URL') ?: Client::DEFAULT_BASE_URL, '/');
    $state = $archive . '.state';
    clearstatcache();
    $etag = null;
    if (is_file($state) && is_file($archive)) {
        $parts = file($state, FILE_IGNORE_NEW_LINES);
        if (is_array($parts) && count($parts) === 3 && $parts[0] === $base
            && $parts[2] !== '' && strpbrk($parts[2], "\r\n\0") === false
            && validZip($archive) && hash_file('sha256', $archive) === $parts[1]) {
            $etag = $parts[2];
        }
    }
    $temp = tempnam($directory, '.ekssl-zip-');
    $marker = null;
    if ($temp === false) throw new RuntimeException('Cannot create temporary ZIP');
    try {
        if (dirname($temp) !== $directory) throw new RuntimeException('Cannot create ZIP in target directory');
        $stream = fopen($temp, 'wb');
        if (!$stream) throw new RuntimeException('Cannot open temporary ZIP');
        try {
            $result = (new Client(null, $base))->downloadLatest($id, $stream, $etag);
            if (!fflush($stream)) throw new RuntimeException('Cannot flush temporary ZIP');
        } finally {
            if (!$closeTarget($stream)) throw new RuntimeException('Cannot close temporary ZIP');
        }
        if ($result->notModified) {
            echo "304 未更新 ", $archive, PHP_EOL;
            return;
        }
        // The SDK checked Content-Length when present. Check the closed file against its write count.
        if (!validZip($temp, $result->bytesWritten)) throw new RuntimeException('Invalid certificate ZIP');
        $marker = tempnam($directory, '.ekssl-state-');
        if ($marker === false || dirname($marker) !== $directory) throw new RuntimeException('Cannot create state file');
        $digest = hash_file('sha256', $temp);
        if ($digest === false) throw new RuntimeException('Cannot hash ZIP');
        $data = "$base\n$digest\n" . $result->etag . "\n";
        if (file_put_contents($marker, $data) !== strlen($data)) throw new RuntimeException('Cannot write state file');
        if (!rename($temp, $archive)) throw new RuntimeException('Cannot install download');
        if (!rename($marker, $state)) throw new RuntimeException('Cannot update state, retry the download');
        echo "200 已更新 ", $archive, PHP_EOL;
    } finally {
        foreach ([$temp, $marker] as $file) if (is_string($file) && is_file($file)) unlink($file);
    }
}

/** Check the structure of a single-volume certificate ZIP without extracting or checking CRCs. */
function validZip(string $path, ?int $expectedSize = null): bool
{
    $file = @fopen($path, 'rb');
    if (!$file) return false;
    try {
        $size = fstat($file)['size'] ?? 0;
        if ($size < 30 + 46 + 22 || ($expectedSize !== null && $expectedSize !== $size)
            || fread($file, 4) !== "PK\x03\x04") return false;

        // The 22-byte end record can be followed by a 16-bit comment.
        $length = min($size, 22 + 65535);
        if (fseek($file, -$length, SEEK_END) !== 0) return false;
        $tail = fread($file, $length);
        if ($tail === false || strlen($tail) !== $length) return false;
        $offset = -22;
        while (($pos = strrpos($tail, "PK\x05\x06", $offset)) !== false) {
            $end = unpack('vdisk/vstart/vcount/vtotal/Vlength/Voffset/vcomment', $tail, $pos + 4);
            if ($pos + 22 + $end['comment'] === $length && $end['disk'] === 0 && $end['start'] === 0
                && $end['count'] === $end['total'] && $end['count'] > 0
                && $end['offset'] + $end['length'] === $size - $length + $pos) {
                return validZipDirectory($file, $end);
            }
            if ($pos === 0) break;
            $offset = $pos - $length - 1;
        }
        return false;
    } finally {
        fclose($file);
    }
}

function validZipDirectory($file, array $end): bool
{
    $position = $end['offset'];
    $limit = $position + $end['length'];
    $hasFile = false;
    for ($i = 0; $i < $end['count']; $i++) {
        if ($position + 46 > $limit || fseek($file, $position) !== 0) return false;
        $header = fread($file, 46);
        if (!$header || strlen($header) !== 46 || substr($header, 0, 4) !== "PK\x01\x02") return false;
        $item = unpack('Vpacked/x4/vname/vextra/vcomment/vdisk/x6/Vlocal', $header, 20);
        $position += 46 + $item['name'] + $item['extra'] + $item['comment'];
        if ($item['disk'] !== 0 || $item['name'] === 0 || $position > $limit) return false;
        $name = fread($file, $item['name']);
        if ($name === false || strlen($name) !== $item['name']) return false;
        if (substr($name, -1) !== '/') $hasFile = true;

        if ($item['local'] + 30 > $end['offset'] || fseek($file, $item['local']) !== 0) return false;
        $local = fread($file, 30);
        if (!$local || strlen($local) !== 30 || substr($local, 0, 4) !== "PK\x03\x04") return false;
        $lengths = unpack('vname/vextra', $local, 26);
        $data = $item['local'] + 30 + $lengths['name'] + $lengths['extra'];
        if ($data + $item['packed'] > $end['offset']) return false;
    }
    return $hasFile && $position === $limit;
}
