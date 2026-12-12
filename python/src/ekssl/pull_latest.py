"""Run with python -m ekssl.pull_latest CERTIFICATE_ID [DIRECTORY]."""
import argparse
import hashlib
import os
import re
import struct
import tempfile
import zipfile
from contextlib import ExitStack
from pathlib import Path

from . import Client
from .transport import DEFAULT_BASE_URL


def _archive_digest(path, expected_size=None):
    """Validate an ordinary single-volume ZIP without decompressing the payload."""
    checksum = hashlib.sha256()
    with path.open("rb") as source:
        size = os.fstat(source.fileno()).st_size
        if not size or (expected_size is not None and size != expected_size):
            raise ValueError("certificate ZIP length mismatch")
        if source.read(4) != b"PK\x03\x04":
            raise ValueError("invalid certificate ZIP signature")
        with zipfile.ZipFile(source) as archive:
            # ZipFile accepts self-extracting archives and truncated comments.
            # Require the central directory to end exactly at the end record.
            end = size - 22 - len(archive.comment)
            if end < 4:
                raise ValueError("truncated ZIP end record")
            source.seek(end)
            signature, disk, first, local_count, count, length, offset, comment_length = (
                struct.unpack("<4s4H2IH", source.read(22))
            )
            entries = archive.infolist()
            if (signature != b"PK\x05\x06" or disk or first or count == 0xFFFF
                    or count != local_count or count != len(entries)
                    or length == 0xFFFFFFFF or offset == 0xFFFFFFFF
                    or offset < 4 or offset + length != end or comment_length != len(archive.comment)
                    or any(not entry.filename or not 0 <= entry.header_offset < offset for entry in entries)
                    or all(entry.is_dir() for entry in entries)):
                raise ValueError("invalid or unsupported ZIP directory")
        source.seek(0)
        for chunk in iter(lambda: source.read(65536), b""):
            checksum.update(chunk)
    return checksum.hexdigest()


def pull(certificate_id, directory):
    if not re.fullmatch(r"[A-Za-z0-9_-]{1,100}", certificate_id):
        raise ValueError("Invalid certificate ID")
    base = (os.getenv("EKSSL_BASE_URL") or DEFAULT_BASE_URL).rstrip("/")
    directory.mkdir(mode=0o700, parents=True, exist_ok=True)
    lock = directory / (certificate_id + ".zip.lock")
    lock.mkdir(mode=0o700)
    try:
        _pull_locked(certificate_id, directory, base)
    finally:
        lock.rmdir()


def _pull_locked(certificate_id, directory, base):
    archive = directory / (certificate_id + ".zip")
    state = directory / (certificate_id + ".zip.state")
    etag = None
    try:
        origin, checksum, saved = state.read_text(encoding="utf-8").splitlines()
        if (origin == base and saved and saved.isascii() and saved.isprintable()
                and _archive_digest(archive) == checksum):
            etag = saved
    except (FileNotFoundError, ValueError, zipfile.BadZipFile, NotImplementedError, struct.error):
        pass
    with Client(base_url=base) as client, ExitStack() as cleanup:
        with tempfile.NamedTemporaryFile(dir=directory, delete=False) as stream:
            temp = Path(stream.name)
            cleanup.callback(temp.unlink, missing_ok=True)
            result = client.download_latest(certificate_id, stream, etag=etag)
        if result.not_modified:
            print("304 未更新", archive)
            return
        checksum = _archive_digest(temp, result.bytes_written)
        with tempfile.NamedTemporaryFile(dir=directory, delete=False, mode="w", encoding="utf-8") as writer:
            marker = Path(writer.name)
            cleanup.callback(marker.unlink, missing_ok=True)
            writer.write("{}\n{}\n{}\n".format(base, checksum, result.etag))
        temp.replace(archive)
        marker.replace(state)
        print("200 已更新", archive)


def main():
    parser = argparse.ArgumentParser(description="拉取最新证书 ZIP")
    parser.add_argument("certificate_id")
    parser.add_argument("directory", type=Path, nargs="?", default=Path("."))
    args = parser.parse_args()
    pull(args.certificate_id, args.directory)


if __name__ == "__main__":
    main()
