package com.ekssl.sdk.examples;

import com.ekssl.sdk.Download;
import com.ekssl.sdk.EksslClient;
import java.io.IOException;
import java.io.InputStream;
import java.io.OutputStream;
import java.io.RandomAccessFile;
import java.nio.ByteBuffer;
import java.nio.ByteOrder;
import java.nio.charset.StandardCharsets;
import java.nio.file.FileAlreadyExistsException;
import java.nio.file.Files;
import java.nio.file.LinkOption;
import java.nio.file.Path;
import java.nio.file.Paths;
import java.nio.file.StandardCopyOption;
import java.nio.file.attribute.FileAttribute;
import java.nio.file.attribute.PosixFilePermissions;
import java.security.DigestOutputStream;
import java.security.MessageDigest;
import java.util.Arrays;
import java.util.List;
import java.util.zip.ZipException;
import java.util.zip.ZipFile;

public final class PullLatest {
    private PullLatest() {}

    interface TargetFactory {
        OutputStream open(Path path) throws IOException;
    }

    static String digest(Path path) throws Exception {
        MessageDigest hash = MessageDigest.getInstance("SHA-256");
        try (InputStream in = Files.newInputStream(path)) {
            byte[] buf = new byte[65536];
            int n;
            while ((n = in.read(buf)) != -1) hash.update(buf, 0, n);
        }
        return hex(hash.digest());
    }

    private static String hex(byte[] bytes) {
        StringBuilder out = new StringBuilder(64);
        for (byte b : bytes) out.append(String.format("%02x", b & 255));
        return out.toString();
    }

    // Only accept a single-disk ZIP32 archive. Do not extract entries or read their payloads.
    static void validateZip(Path path) throws IOException {
        int count;
        try (RandomAccessFile file = new RandomAccessFile(path.toFile(), "r")) {
            long size = file.length();
            if (size < 22 || file.readInt() != 0x504b0304) throw new ZipException("Invalid ZIP file header");
            // An end record is 22 bytes plus a variable comment of up to 65535 bytes.
            int length = (int) Math.min(size, 22 + 65535);
            file.seek(size - length);
            ByteBuffer tail = ByteBuffer.allocate(length).order(ByteOrder.LITTLE_ENDIAN);
            file.readFully(tail.array());
            int end = length - 22;
            while (end >= 0 && (tail.getInt(end) != 0x06054b50
                    || Short.toUnsignedInt(tail.getShort(end + 20)) != length - end - 22)) end--;
            if (end < 0) throw new ZipException("Missing ZIP end record");
            count = Short.toUnsignedInt(tail.getShort(end + 10));
            long directorySize = Integer.toUnsignedLong(tail.getInt(end + 12));
            long offset = Integer.toUnsignedLong(tail.getInt(end + 16));
            if (tail.getInt(end + 4) != 0 || Short.toUnsignedInt(tail.getShort(end + 8)) != count
                    || count == 0 || count == 0xffff || offset < 30 || offset == 0xffffffffL
                    || directorySize < 46L * count || directorySize == 0xffffffffL
                    || offset + directorySize != size - length + end) {
                throw new ZipException("Invalid ZIP central directory");
            }
        }
        try (ZipFile archive = new ZipFile(path.toFile())) {
            if (archive.size() != count || archive.stream().noneMatch(e -> !e.isDirectory() && !e.getName().isEmpty())) {
                throw new ZipException("Invalid ZIP entries");
            }
        } catch (IllegalArgumentException e) {
            throw new IOException("Invalid ZIP entry name", e);
        }
    }

    private static String cachedTag(Path zip, Path state, String base) throws Exception {
        if (!Files.isRegularFile(zip, LinkOption.NOFOLLOW_LINKS)
                || !Files.isRegularFile(state, LinkOption.NOFOLLOW_LINKS)) return null;
        try {
            if (Files.size(state) > 16384) return null;
            List<String> saved = Files.readAllLines(state, StandardCharsets.UTF_8);
            if (saved.size() != 3 || !saved.get(0).equals(base)
                    || !saved.get(2).matches("(?:W/)?\"[!#-~]*\"")) return null;
            validateZip(zip);
            return saved.get(1).equals(digest(zip)) ? saved.get(2) : null;
        } catch (IOException ignored) {
            // An unreadable marker or invalid archive cannot justify a conditional request.
            return null;
        }
    }

    public static void main(String[] args) throws Exception {
        if (args.length < 1 || args.length > 2 || !args[0].matches("[A-Za-z0-9_-]{1,100}")) {
            throw new IllegalArgumentException("usage: PullLatest CERTIFICATE_ID [DIRECTORY]");
        }
        String base = System.getenv("EKSSL_BASE_URL");
        if (base == null || base.isEmpty()) base = "https://openapi.ekssl.com/v1";
        base = base.replaceAll("/+$", "");
        EksslClient client = new EksslClient.Builder(System.getenv("EKSSL_API_KEY")).baseUrl(base).build();
        pull(args[0], Paths.get(args.length == 2 ? args[1] : "."), base, client, Files::newOutputStream);
    }

    static void pull(String id, Path dir, String base, EksslClient client, TargetFactory targets) throws Exception {
        FileAttribute<?>[] permissions = dir.getFileSystem().supportedFileAttributeViews().contains("posix")
                ? new FileAttribute<?>[]{PosixFilePermissions.asFileAttribute(PosixFilePermissions.fromString("rwx------"))}
                : new FileAttribute<?>[0];
        Files.createDirectories(dir, permissions);
        Path lock = dir.resolve(id + ".zip.lock");
        try {
            Files.createDirectory(lock, permissions);
        } catch (FileAlreadyExistsException e) {
            throw new IOException("Download lock already exists: " + lock, e);
        }
        try {
            download(id, dir, base, client, targets);
        } finally {
            Files.delete(lock);
        }
    }

    private static void download(String id, Path dir, String base, EksslClient client, TargetFactory targets) throws Exception {
        Path zip = dir.resolve(id + ".zip"), state = dir.resolve(id + ".zip.state");
        String etag = cachedTag(zip, state, base);
        Path temp = Files.createTempFile(dir, ".ekssl-zip-", null);
        Path marker = null;
        try {
            Download result;
            MessageDigest hash = MessageDigest.getInstance("SHA-256");
            try (OutputStream target = new DigestOutputStream(targets.open(temp), hash)) {
                result = client.downloadLatest(id, target, etag);
            }
            if (result.notModified) {
                System.out.println("304 未更新 " + zip);
                return;
            }
            if (result.bytesWritten == 0 || result.bytesWritten != Files.size(temp)) {
                throw new IOException("Incomplete ZIP file");
            }
            validateZip(temp);
            marker = Files.createTempFile(dir, ".ekssl-state-", null);
            Files.write(marker, Arrays.asList(base, hex(hash.digest()), result.etag), StandardCharsets.UTF_8);
            Files.move(temp, zip, StandardCopyOption.ATOMIC_MOVE, StandardCopyOption.REPLACE_EXISTING);
            Files.move(marker, state, StandardCopyOption.ATOMIC_MOVE, StandardCopyOption.REPLACE_EXISTING);
            System.out.println("200 已更新 " + zip);
        } finally {
            Files.deleteIfExists(temp);
            if (marker != null) Files.deleteIfExists(marker);
        }
    }
}
