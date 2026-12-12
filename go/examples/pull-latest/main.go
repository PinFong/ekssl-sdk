// Command pull-latest updates one local ZIP after a complete conditional download.
package main

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"io/ioutil"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	ekssl "github.com/PinFong/ekssl-sdk/go"
)

func digest(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	_, err = io.Copy(h, f)
	return hex.EncodeToString(h.Sum(nil)), err
}

// checkZIP verifies the ordinary, single-volume ZIP layout without inflating
// entries. The SDK has already checked the HTTP length when one was supplied.
func checkZIP(path string, written int64) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	size := info.Size()
	if !info.Mode().IsRegular() || size < 22 || (written >= 0 && size != written) {
		return zip.ErrFormat
	}
	var header [4]byte
	if _, err = f.ReadAt(header[:], 0); err != nil || string(header[:]) != "PK\x03\x04" {
		return zip.ErrFormat
	}

	// Check the end record before archive/zip allocates from untrusted counts
	// on older Go versions. Its 16-bit comment length bounds the search.
	n := int64(22 + 65535)
	if size < n {
		n = size
	}
	tail := make([]byte, n)
	if _, err = f.ReadAt(tail, size-n); err != nil {
		return err
	}
	i := bytes.LastIndex(tail[:len(tail)-18], []byte("PK\x05\x06"))
	if i < 0 {
		return zip.ErrFormat
	}
	end := tail[i:]
	le := binary.LittleEndian
	count := le.Uint16(end[10:])
	length := le.Uint32(end[12:])
	offset := le.Uint32(end[16:])
	if le.Uint32(end[4:]) != 0 || count == 0 || count == 0xffff || count != le.Uint16(end[8:]) ||
		length == 0xffffffff || offset == 0xffffffff || len(end) != 22+int(le.Uint16(end[20:])) ||
		int64(offset)+int64(length) != size-int64(len(end)) || int64(length) < 46*int64(count) {
		return zip.ErrFormat
	}
	z, err := zip.NewReader(f, size)
	if err != nil {
		return err
	}
	if len(z.File) != int(count) {
		return zip.ErrFormat
	}
	hasFile := false
	for _, entry := range z.File {
		data, err := entry.DataOffset()
		if err != nil || data < 0 || data > int64(offset) || entry.CompressedSize64 > uint64(int64(offset)-data) {
			return zip.ErrFormat
		}
		if entry.Name != "" && !entry.FileInfo().IsDir() {
			hasFile = true
		}
	}
	if !hasFile {
		return zip.ErrFormat
	}
	return nil
}

func pull(id, dir string, closeTarget func(*os.File) error) (err error) {
	if !regexp.MustCompile("^[A-Za-z0-9_-]{1,100}$").MatchString(id) {
		return fmt.Errorf("invalid certificate ID")
	}
	base := strings.TrimRight(os.Getenv("EKSSL_BASE_URL"), "/")
	if base == "" {
		base = ekssl.DefaultBaseURL
	}
	client, err := ekssl.NewClient(ekssl.Config{BaseURL: base})
	if err != nil {
		return err
	}
	defer client.CloseIdleConnections()
	if err = os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	archive := filepath.Join(dir, id+".zip")
	// All four Demos use this per-certificate lock before reading either file.
	lock := archive + ".lock"
	if err = os.Mkdir(lock, 0700); err != nil {
		return fmt.Errorf("cannot lock certificate: %w", err)
	}
	defer func() {
		if e := os.Remove(lock); e != nil && err == nil {
			err = fmt.Errorf("cannot remove certificate lock: %w", e)
		}
	}()
	state := archive + ".state"
	etag := ""
	if data, e := ioutil.ReadFile(state); e == nil {
		parts := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
		if len(parts) == 3 && parts[0] == base && parts[2] != "" && !strings.ContainsRune(parts[2], '\r') && checkZIP(archive, -1) == nil {
			if actual, e := digest(archive); e == nil && actual == parts[1] {
				etag = parts[2]
			}
		}
	}
	f, err := ioutil.TempFile(dir, ".ekssl-zip-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	hash := sha256.New()
	meta, downloadErr := client.DownloadLatest(context.Background(), id, io.MultiWriter(f, hash), etag)
	closeErr := closeTarget(f)
	if downloadErr != nil {
		return downloadErr
	}
	if closeErr != nil {
		return closeErr
	}
	if meta.NotModified {
		fmt.Println("304 未更新", archive)
		return nil
	}
	if err = checkZIP(f.Name(), meta.BytesWritten); err != nil {
		return fmt.Errorf("invalid certificate ZIP: %w", err)
	}
	info, err := ioutil.TempFile(dir, ".ekssl-state-")
	if err != nil {
		return err
	}
	defer os.Remove(info.Name())
	_, writeErr := fmt.Fprintf(info, "%s\n%x\n%s\n", base, hash.Sum(nil), meta.ETag)
	closeErr = info.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	if err = os.Rename(f.Name(), archive); err != nil {
		return err
	}
	if err = os.Rename(info.Name(), state); err != nil {
		return err
	}
	fmt.Println("200 已更新", archive)
	return nil
}

func main() {
	if len(os.Args) < 2 || len(os.Args) > 3 {
		fmt.Fprintln(os.Stderr, "usage: pull-latest CERTIFICATE_ID [DIRECTORY]")
		os.Exit(2)
	}
	dir := "."
	if len(os.Args) == 3 {
		dir = os.Args[2]
	}
	if err := pull(os.Args[1], dir, (*os.File).Close); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
