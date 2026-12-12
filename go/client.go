// Package ekssl provides a synchronous client for the EKSSL public certificate API.
package ekssl

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/ioutil"
	"mime"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const Version = "0.1.1"
const DefaultBaseURL = "https://openapi.ekssl.com/v1"

// Config may be empty when EKSSL_API_KEY is set. Durations of zero use the defaults.
type Config struct {
	APIKey         string
	BaseURL        string
	Transport      http.RoundTripper
	ConnectTimeout time.Duration
	ReadTimeout    time.Duration
	Timeout        time.Duration
}

type Client struct {
	baseURL     string
	key         string
	http        *http.Client
	readTimeout time.Duration
	timeout     time.Duration
}

func NewClient(cfg Config) (*Client, error) {
	if cfg.APIKey == "" {
		cfg.APIKey = os.Getenv("EKSSL_API_KEY")
	}
	if cfg.APIKey == "" || strings.ContainsAny(cfg.APIKey, "\r\n") {
		return nil, errors.New("invalid or missing API key")
	}
	if cfg.BaseURL == "" {
		cfg.BaseURL = DefaultBaseURL
	}
	u, err := url.Parse(cfg.BaseURL)
	if err != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return nil, errors.New("invalid API base URL")
	}
	ip := net.ParseIP(u.Hostname())
	loopback := u.Hostname() == "localhost" || (ip != nil && ip.IsLoopback())
	if u.Scheme != "https" && !(u.Scheme == "http" && loopback) {
		return nil, errors.New("API base URL requires HTTPS")
	}
	if cfg.Timeout < 0 || cfg.ConnectTimeout < 0 || cfg.ReadTimeout < 0 {
		return nil, errors.New("timeouts must be positive")
	}
	if cfg.Timeout == 0 {
		cfg.Timeout = 90 * time.Second
	}
	if cfg.ReadTimeout == 0 {
		cfg.ReadTimeout = 65 * time.Second
	}
	if cfg.ConnectTimeout == 0 {
		cfg.ConnectTimeout = 5 * time.Second
	}
	if cfg.Transport == nil {
		// The host can replace http.DefaultTransport with any RoundTripper.
		// Keep the SDK defaults independent and honor explicit overrides above.
		cfg.Transport = &http.Transport{
			Proxy:                 http.ProxyFromEnvironment,
			DialContext:           (&net.Dialer{Timeout: cfg.ConnectTimeout, KeepAlive: 30 * time.Second}).DialContext,
			ForceAttemptHTTP2:     true,
			MaxIdleConns:          100,
			IdleConnTimeout:       90 * time.Second,
			ExpectContinueTimeout: time.Second,
			TLSClientConfig:       &tls.Config{MinVersion: tls.VersionTLS12},
			TLSHandshakeTimeout:   cfg.ConnectTimeout,
			ResponseHeaderTimeout: cfg.ReadTimeout,
		}
	}
	client := &http.Client{Transport: cfg.Transport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	return &Client{strings.TrimRight(cfg.BaseURL, "/"), cfg.APIKey, client, cfg.ReadTimeout, cfg.Timeout}, nil
}

// CloseIdleConnections releases pooled connections that are currently unused.
func (c *Client) CloseIdleConnections() { c.http.CloseIdleConnections() }

type Metadata struct {
	// Raw contains the JSON response including any new server fields.
	Raw                json.RawMessage
	StatusCode         int
	RequestID          string
	Location           string
	ETag               string
	CertificateVersion string
	VersionScheme      string
	NotModified        bool
	BytesWritten       int64
	IdempotencyKey     string
}

// ResponseMetadata returns the HTTP fields common to all successful calls.
func (m Metadata) ResponseMetadata() Metadata { return m }

// APIError describes an unsuccessful HTTP response, including errors from a proxy.
type APIError struct {
	Metadata
	Code        string
	Message     string
	OperationID string
	RetryAfter  string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("EKSSL HTTP %d %s: %s", e.StatusCode, e.Code, e.Message)
}

// RequestError retains the idempotency key when a write's outcome is unknown.
type RequestError struct {
	IdempotencyKey string
	Err            error
}

func (e *RequestError) Error() string { return e.Err.Error() }
func (e *RequestError) Unwrap() error { return e.Err }

type request struct {
	method, path, mode, etag, key string
	segments                      []string
	query                         url.Values
	body                          interface{}
	target                        io.Writer
}

var idemPattern = regexp.MustCompile("^[A-Za-z0-9_.:-]{16,100}$")

func (c *Client) do(ctx context.Context, call request, result interface{}) (meta Metadata, err error) {
	if ctx == nil {
		return meta, errors.New("nil context")
	}
	if (call.mode == "latest" || call.mode == "download") && call.target == nil {
		return meta, errors.New("download needs a writer")
	}
	path := call.path
	for _, v := range call.segments {
		if v == "" || v == "." || v == ".." || strings.ContainsAny(v, "/\\?#\r\n") {
			return meta, errors.New("invalid path parameter")
		}
		i := strings.IndexByte(path, '{')
		j := strings.IndexByte(path, '}')
		path = path[:i] + url.PathEscape(v) + path[j+1:]
	}
	endpoint := c.baseURL + path
	if len(call.query) > 0 {
		endpoint += "?" + call.query.Encode()
	}
	var body []byte
	if call.body != nil {
		if call.key == "" {
			var buf [16]byte
			if _, err = rand.Read(buf[:]); err != nil {
				return meta, err
			}
			call.key = hex.EncodeToString(buf[:])
		}
		if !idemPattern.MatchString(call.key) {
			return meta, errors.New("invalid Idempotency-Key")
		}
		body, err = json.Marshal(call.body)
		if err != nil {
			return meta, err
		}
	}
	meta.IdempotencyKey = call.key
	if call.key != "" {
		defer func() {
			if err != nil {
				var api *APIError
				if !errors.As(err, &api) {
					err = &RequestError{call.key, err}
				}
			}
		}()
	}
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	for attempt := 0; ; attempt++ {
		// A stalled read cancels this attempt, leaving the shared deadline intact.
		attemptCtx, stop := context.WithCancel(ctx)
		req, e := http.NewRequestWithContext(attemptCtx, call.method, endpoint, bytes.NewReader(body))
		if e != nil {
			stop()
			return meta, e
		}
		// The SDK owns replay of requests with a body.
		req.GetBody = nil
		req.Header.Set("Authorization", "Bearer "+c.key)
		req.Header.Set("User-Agent", "ekssl-sdk-go/"+Version)
		req.Header.Set("Accept-Encoding", "identity")
		if call.mode != "" {
			req.Header.Set("Accept", "application/zip")
		} else {
			req.Header.Set("Accept", "application/json")
		}
		if call.body != nil {
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Idempotency-Key", call.key)
		}
		if call.etag != "" {
			req.Header.Set("If-None-Match", call.etag)
		}
		resp, e := c.http.Do(req)
		if e != nil {
			stop()
			if attempt < 2 && transient(e) && wait(ctx, time.Duration(1<<uint(attempt))*200*time.Millisecond) {
				continue
			}
			return meta, e
		}
		m := Metadata{StatusCode: resp.StatusCode, RequestID: resp.Header.Get("X-Request-ID"), Location: resp.Header.Get("Location"),
			ETag: resp.Header.Get("ETag"), CertificateVersion: resp.Header.Get("X-Certificate-Version"),
			VersionScheme: resp.Header.Get("X-Certificate-Version-Scheme"), IdempotencyKey: call.key}
		read := idleReader{src: resp.Body, idle: c.readTimeout, cancel: stop}
		// Inspect the error body before deciding to replay a rate-limited write.
		retry, e := receive(resp, &read, call, result, &m)
		resp.Body.Close()
		stop()
		var api *APIError
		if attempt < 2 && errors.As(e, &api) && api.StatusCode == http.StatusTooManyRequests && api.OperationID == "" {
			if delay, ok := retryAfter(api.RetryAfter); ok && wait(ctx, delay) {
				continue
			}
		}
		if e != nil && retry && attempt < 2 && transient(e) && wait(ctx, time.Duration(1<<uint(attempt))*200*time.Millisecond) {
			continue
		}
		return m, e
	}
}

type idleReader struct {
	src    io.Reader
	idle   time.Duration
	cancel context.CancelFunc
	timer  *time.Timer
}

func (r *idleReader) Read(p []byte) (int, error) {
	// Only measure time spent reading, never time spent writing to the caller.
	if r.timer == nil {
		r.timer = time.AfterFunc(r.idle, r.cancel)
	} else {
		r.timer.Reset(r.idle)
	}
	n, err := r.src.Read(p)
	if !r.timer.Stop() {
		return n, fmt.Errorf("response read timeout: %w", context.DeadlineExceeded)
	}
	return n, err
}

func receive(resp *http.Response, reader io.Reader, call request, result interface{}, m *Metadata) (bool, error) {
	code := resp.StatusCode
	if code == 304 && (call.mode == "latest" || call.mode == "head") {
		if call.etag == "" || m.ETag == "" || m.CertificateVersion == "" || m.VersionScheme == "" {
			return false, errors.New("invalid conditional response")
		}
		m.NotModified = true
		return false, nil
	}
	if code < 200 || code >= 300 {
		a := &APIError{Metadata: *m, Message: resp.Status, RetryAfter: resp.Header.Get("Retry-After")}
		var fields struct {
			Code        string
			Error       string
			OperationID string `json:"operation_id"`
			RequestID   string `json:"request_id"`
		}
		if json.NewDecoder(io.LimitReader(reader, 128<<10)).Decode(&fields) == nil {
			a.Code = fields.Code
			a.OperationID = fields.OperationID
			if a.RequestID == "" {
				a.RequestID = fields.RequestID
			}
			if fields.Error != "" {
				a.Message = fields.Error
			}
		}
		return false, a
	}
	if call.mode != "" {
		if code != 200 {
			return false, fmt.Errorf("unexpected download status %d", code)
		}
		if call.mode != "download" && (m.ETag == "" || m.CertificateVersion == "" || m.VersionScheme == "") {
			return false, errors.New("missing certificate version headers")
		}
		if call.mode == "head" {
			return false, nil
		}
		typ, _, _ := mime.ParseMediaType(resp.Header.Get("Content-Type"))
		if typ != "application/zip" {
			return false, errors.New("expected application/zip")
		}
		n, err := io.Copy(call.target, reader)
		m.BytesWritten = n
		if err == nil && resp.ContentLength >= 0 && n != resp.ContentLength {
			err = io.ErrUnexpectedEOF
		}
		return false, err
	}
	data, err := ioutil.ReadAll(reader)
	if err != nil {
		return true, err
	}
	if resp.ContentLength >= 0 && int64(len(data)) != resp.ContentLength {
		return true, io.ErrUnexpectedEOF
	}
	if trimmed := bytes.TrimSpace(data); len(trimmed) == 0 || trimmed[0] != '{' {
		return false, errors.New("expected an EKSSL JSON object")
	}
	m.Raw = json.RawMessage(data)
	if err = json.Unmarshal(data, result); err != nil {
		return false, fmt.Errorf("invalid EKSSL JSON: %w", err)
	}
	return false, nil
}

func retryAfter(raw string) (time.Duration, bool) {
	if n, e := strconv.ParseUint(raw, 10, 31); e == nil {
		return time.Duration(n) * time.Second, true
	}
	t, e := http.ParseTime(raw)
	if e != nil {
		return 0, false
	}
	d := time.Until(t)
	if d < 0 {
		d = 0
	}
	return d, true
}
func fits(ctx context.Context, d time.Duration) bool {
	end, ok := ctx.Deadline()
	return ctx.Err() == nil && (!ok || time.Until(end) > d)
}
func wait(ctx context.Context, d time.Duration) bool {
	if !fits(ctx, d) {
		return false
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return ctx.Err() == nil
	}
}
func transient(err error) bool {
	var n net.Error
	if errors.Is(err, context.Canceled) {
		return false
	}
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		return true
	}
	if errors.As(err, &n) && n.Timeout() {
		return true
	}
	var op *net.OpError
	return errors.As(err, &op)
}
