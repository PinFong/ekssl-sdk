// Code generated from the EKSSL OpenAPI specification. DO NOT EDIT.
package ekssl

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"strconv"
)

type Certificate struct {
	Actions               map[string]interface{} `json:"actions,omitempty"`
	CA                    string                 `json:"ca,omitempty"`
	Domains               []string               `json:"domains"`
	DraftRevision         int64                  `json:"draft_revision,omitempty"`
	ExpiresAt             string                 `json:"expires_at,omitempty"`
	ID                    string                 `json:"id"`
	KeyAlgorithm          string                 `json:"key_algorithm,omitempty"`
	KeySource             string                 `json:"key_source,omitempty"`
	LatestRevocationQuery string                 `json:"latest_revocation_query,omitempty"`
	LatestVersionNumber   int64                  `json:"latest_version_number,omitempty"`
	ProjectBlocked        bool                   `json:"project_blocked,omitempty"`
	RenewalStatus         string                 `json:"renewal_status,omitempty"`
	Status                string                 `json:"status"`
}

type IssuanceRetry struct {
	AutomaticAt   string `json:"automatic_at,omitempty"`
	CheckRequired bool   `json:"check_required,omitempty"`
	ManualAt      string `json:"manual_at,omitempty"`
	ManualBlocked bool   `json:"manual_blocked,omitempty"`
	Reason        string `json:"reason,omitempty"`
	ReconcileAt   string `json:"reconcile_at,omitempty"`
	Scope         string `json:"scope,omitempty"`
}

type Operation struct {
	CertificateID string         `json:"certificate_id"`
	Code          string         `json:"code,omitempty"`
	Error         string         `json:"error,omitempty"`
	Kind          string         `json:"kind"`
	Message       string         `json:"message,omitempty"`
	OperationID   string         `json:"operation_id"`
	Retry         *IssuanceRetry `json:"retry,omitempty"`
	RetryAt       string         `json:"retry_at,omitempty"`
	State         string         `json:"state"`
	TaskID        string         `json:"task_id,omitempty"`
	TaskSource    string         `json:"task_source,omitempty"`
	VersionNumber int64          `json:"version_number,omitempty"`
}

type Verification struct {
	CAARecords       []map[string]interface{} `json:"caa_records,omitempty"`
	HasIPv6Exception bool                     `json:"has_ipv6_exception,omitempty"`
	HTTPRecords      []map[string]interface{} `json:"http_records,omitempty"`
	Ready            bool                     `json:"ready"`
	Records          []map[string]interface{} `json:"records,omitempty"`
	Target           string                   `json:"target"`
}

type CertificateVersion struct {
	CA               string `json:"ca,omitempty"`
	CAEnvironment    string `json:"ca_environment,omitempty"`
	KeySource        string `json:"key_source,omitempty"`
	NotAfter         string `json:"not_after"`
	NotBefore        string `json:"not_before,omitempty"`
	RevocationQuery  string `json:"revocation_query"`
	RevocationStatus string `json:"revocation_status"`
	VersionNumber    int64  `json:"version_number"`
}

type GetCapabilitiesResult struct {
	Metadata           `json:"-"`
	AutoRenewAvailable bool                     `json:"auto_renew_available,omitempty"`
	Cas                []map[string]interface{} `json:"cas,omitempty"`
	DefaultCA          string                   `json:"default_ca,omitempty"`
	DefaultCADirectory string                   `json:"default_ca_directory,omitempty"`
}

// GetCapabilities 查询 CA 和产品能力。
func (c *Client) GetCapabilities(ctx context.Context) (*GetCapabilitiesResult, error) {
	var out GetCapabilitiesResult
	meta, err := c.do(ctx, request{
		method: "GET",
		path:   "/capabilities",
	}, &out)
	if err != nil {
		return nil, err
	}
	out.Metadata = meta
	return &out, nil
}

type ListCertificatesResult struct {
	Metadata       `json:"-"`
	ActiveCount    int64         `json:"active_count,omitempty"`
	Certificates   []Certificate `json:"certificates,omitempty"`
	Limit          int64         `json:"limit,omitempty"`
	Offset         int64         `json:"offset,omitempty"`
	RefreshAfterMS int64         `json:"refresh_after_ms,omitempty"`
	Total          int64         `json:"total,omitempty"`
}

type ListCertificatesOptions struct {
	Q         string `json:"q,omitempty"`
	Status    string `json:"status,omitempty"`
	CA        string `json:"ca,omitempty"`
	ProjectID string `json:"project_id,omitempty"`
	Limit     int64  `json:"limit,omitempty"`
	Offset    int64  `json:"offset,omitempty"`
}

// ListCertificates 分页查询证书。
func (c *Client) ListCertificates(ctx context.Context, options ListCertificatesOptions) (*ListCertificatesResult, error) {
	query := url.Values{}
	if options.Q != "" {
		query.Set("q", options.Q)
	}
	if options.Status != "" {
		query.Set("status", options.Status)
	}
	if options.CA != "" {
		query.Set("ca", options.CA)
	}
	if options.ProjectID != "" {
		query.Set("project_id", options.ProjectID)
	}
	if options.Limit != 0 {
		query.Set("limit", strconv.FormatInt(options.Limit, 10))
	}
	if options.Offset != 0 {
		query.Set("offset", strconv.FormatInt(options.Offset, 10))
	}
	var out ListCertificatesResult
	meta, err := c.do(ctx, request{
		method: "GET",
		path:   "/certificates",
		query:  query,
	}, &out)
	if err != nil {
		return nil, err
	}
	out.Metadata = meta
	return &out, nil
}

type GetCertificateResult struct {
	Metadata        `json:"-"`
	CanDeploy       bool                     `json:"can_deploy,omitempty"`
	Certificate     *Certificate             `json:"certificate,omitempty"`
	ConfirmationKey string                   `json:"confirmation_key,omitempty"`
	IssueRetryAt    string                   `json:"issue_retry_at,omitempty"`
	Retry           *IssuanceRetry           `json:"retry,omitempty"`
	Submissions     []map[string]interface{} `json:"submissions,omitempty"`
	Verification    *Verification            `json:"verification,omitempty"`
	Versions        []CertificateVersion     `json:"versions,omitempty"`
}

// GetCertificate 查看证书及其操作条件。
func (c *Client) GetCertificate(ctx context.Context, certificateID string) (*GetCertificateResult, error) {
	var out GetCertificateResult
	meta, err := c.do(ctx, request{
		method:   "GET",
		path:     "/certificates/{id}",
		segments: []string{certificateID},
	}, &out)
	if err != nil {
		return nil, err
	}
	out.Metadata = meta
	return &out, nil
}

type ListVersionsResult struct {
	Metadata `json:"-"`
	Versions []CertificateVersion `json:"versions,omitempty"`
}

// ListVersions 查看版本历史。
func (c *Client) ListVersions(ctx context.Context, certificateID string) (*ListVersionsResult, error) {
	var out ListVersionsResult
	meta, err := c.do(ctx, request{
		method:   "GET",
		path:     "/certificates/{id}/versions",
		segments: []string{certificateID},
	}, &out)
	if err != nil {
		return nil, err
	}
	out.Metadata = meta
	return &out, nil
}

type CreateDraftResult struct {
	Metadata      `json:"-"`
	Certificate   *Certificate   `json:"certificate,omitempty"`
	OperationID   string         `json:"operation_id,omitempty"`
	Verification  *Verification  `json:"verification,omitempty"`
	CertificateID string         `json:"certificate_id,omitempty"`
	Code          string         `json:"code,omitempty"`
	Error         string         `json:"error,omitempty"`
	Kind          string         `json:"kind,omitempty"`
	Message       string         `json:"message,omitempty"`
	Retry         *IssuanceRetry `json:"retry,omitempty"`
	RetryAt       string         `json:"retry_at,omitempty"`
	State         string         `json:"state,omitempty"`
	TaskID        string         `json:"task_id,omitempty"`
	TaskSource    string         `json:"task_source,omitempty"`
	VersionNumber int64          `json:"version_number,omitempty"`
}

type CreateDraftRequest struct {
	IdempotencyKey    string            `json:"-"`
	CA                string            `json:"ca,omitempty"`
	CSRPEM            string            `json:"csr_pem,omitempty"`
	Domains           []string          `json:"domains,omitempty"`
	KeyAlgorithm      string            `json:"key_algorithm,omitempty"`
	KeySource         string            `json:"key_source,omitempty"`
	Profile           string            `json:"profile,omitempty"`
	ValidationMethods map[string]string `json:"validation_methods,omitempty"`
}

// CreateDraft 创建证书草稿。
func (c *Client) CreateDraft(ctx context.Context, body CreateDraftRequest) (*CreateDraftResult, error) {
	var out CreateDraftResult
	meta, err := c.do(ctx, request{
		method: "POST",
		path:   "/certificates",
		body:   body,
		key:    body.IdempotencyKey,
	}, &out)
	if err != nil {
		return nil, err
	}
	out.Metadata = meta
	return &out, nil
}

type UpdateDraftResult struct {
	Metadata      `json:"-"`
	Certificate   *Certificate   `json:"certificate,omitempty"`
	OperationID   string         `json:"operation_id,omitempty"`
	Verification  *Verification  `json:"verification,omitempty"`
	CertificateID string         `json:"certificate_id,omitempty"`
	Code          string         `json:"code,omitempty"`
	Error         string         `json:"error,omitempty"`
	Kind          string         `json:"kind,omitempty"`
	Message       string         `json:"message,omitempty"`
	Retry         *IssuanceRetry `json:"retry,omitempty"`
	RetryAt       string         `json:"retry_at,omitempty"`
	State         string         `json:"state,omitempty"`
	TaskID        string         `json:"task_id,omitempty"`
	TaskSource    string         `json:"task_source,omitempty"`
	VersionNumber int64          `json:"version_number,omitempty"`
}

type UpdateDraftRequest struct {
	IdempotencyKey    string            `json:"-"`
	CA                string            `json:"ca"`
	CSRPEM            string            `json:"csr_pem,omitempty"`
	Domains           []string          `json:"domains,omitempty"`
	KeyAlgorithm      string            `json:"key_algorithm,omitempty"`
	KeySource         string            `json:"key_source,omitempty"`
	Profile           string            `json:"profile,omitempty"`
	Revision          int64             `json:"revision"`
	ValidationMethods map[string]string `json:"validation_methods,omitempty"`
}

// UpdateDraft 保存草稿。
func (c *Client) UpdateDraft(ctx context.Context, certificateID string, body UpdateDraftRequest) (*UpdateDraftResult, error) {
	var out UpdateDraftResult
	meta, err := c.do(ctx, request{
		method:   "PUT",
		path:     "/certificates/{id}/draft",
		segments: []string{certificateID},
		body:     body,
		key:      body.IdempotencyKey,
	}, &out)
	if err != nil {
		return nil, err
	}
	out.Metadata = meta
	return &out, nil
}

type AbandonDraftResult struct {
	Metadata      `json:"-"`
	Message       string         `json:"message,omitempty"`
	OperationID   string         `json:"operation_id,omitempty"`
	CertificateID string         `json:"certificate_id,omitempty"`
	Code          string         `json:"code,omitempty"`
	Error         string         `json:"error,omitempty"`
	Kind          string         `json:"kind,omitempty"`
	Retry         *IssuanceRetry `json:"retry,omitempty"`
	RetryAt       string         `json:"retry_at,omitempty"`
	State         string         `json:"state,omitempty"`
	TaskID        string         `json:"task_id,omitempty"`
	TaskSource    string         `json:"task_source,omitempty"`
	VersionNumber int64          `json:"version_number,omitempty"`
}

type AbandonDraftRequest struct {
	IdempotencyKey string `json:"-"`
	Confirmed      bool   `json:"confirmed"`
	Revision       int64  `json:"revision"`
	TaskID         string `json:"task_id,omitempty"`
}

// AbandonDraft 放弃明确失败的申请。
func (c *Client) AbandonDraft(ctx context.Context, certificateID string, body AbandonDraftRequest) (*AbandonDraftResult, error) {
	var out AbandonDraftResult
	meta, err := c.do(ctx, request{
		method:   "POST",
		path:     "/certificates/{id}/abandon",
		segments: []string{certificateID},
		body:     body,
		key:      body.IdempotencyKey,
	}, &out)
	if err != nil {
		return nil, err
	}
	out.Metadata = meta
	return &out, nil
}

type CheckValidationResult struct {
	Metadata        `json:"-"`
	ConfirmationKey string        `json:"confirmation_key,omitempty"`
	Revision        int64         `json:"revision,omitempty"`
	Verification    *Verification `json:"verification,omitempty"`
}

// CheckValidation 检查 DNS、HTTP 和 CAA。
func (c *Client) CheckValidation(ctx context.Context, certificateID string) (*CheckValidationResult, error) {
	var out CheckValidationResult
	meta, err := c.do(ctx, request{
		method:   "POST",
		path:     "/certificates/{id}/check",
		segments: []string{certificateID},
	}, &out)
	if err != nil {
		return nil, err
	}
	out.Metadata = meta
	return &out, nil
}

type IssueCertificateResult struct {
	Metadata        `json:"-"`
	Certificate     *Certificate   `json:"certificate,omitempty"`
	OperationID     string         `json:"operation_id,omitempty"`
	SubmissionID    string         `json:"submission_id,omitempty"`
	SubmissionState string         `json:"submission_state,omitempty"`
	TaskID          string         `json:"task_id,omitempty"`
	TaskSource      string         `json:"task_source,omitempty"`
	CertificateID   string         `json:"certificate_id,omitempty"`
	Code            string         `json:"code,omitempty"`
	Error           string         `json:"error,omitempty"`
	Kind            string         `json:"kind,omitempty"`
	Message         string         `json:"message,omitempty"`
	Retry           *IssuanceRetry `json:"retry,omitempty"`
	RetryAt         string         `json:"retry_at,omitempty"`
	State           string         `json:"state,omitempty"`
	VersionNumber   int64          `json:"version_number,omitempty"`
}

type IssueCertificateRequest struct {
	IdempotencyKey  string `json:"-"`
	AcceptTerms     bool   `json:"accept_terms"`
	AcknowledgeIPv6 bool   `json:"acknowledge_ipv6,omitempty"`
	ConfirmationKey string `json:"confirmation_key"`
	Revision        int64  `json:"revision"`
}

// IssueCertificate 提交首次签发。
func (c *Client) IssueCertificate(ctx context.Context, certificateID string, body IssueCertificateRequest) (*IssueCertificateResult, error) {
	var out IssueCertificateResult
	meta, err := c.do(ctx, request{
		method:   "POST",
		path:     "/certificates/{id}/issue",
		segments: []string{certificateID},
		body:     body,
		key:      body.IdempotencyKey,
	}, &out)
	if err != nil {
		return nil, err
	}
	out.Metadata = meta
	return &out, nil
}

type RenewCertificateResult struct {
	Metadata        `json:"-"`
	Certificate     *Certificate   `json:"certificate,omitempty"`
	OperationID     string         `json:"operation_id,omitempty"`
	SubmissionID    string         `json:"submission_id,omitempty"`
	SubmissionState string         `json:"submission_state,omitempty"`
	TaskID          string         `json:"task_id,omitempty"`
	TaskSource      string         `json:"task_source,omitempty"`
	CertificateID   string         `json:"certificate_id,omitempty"`
	Code            string         `json:"code,omitempty"`
	Error           string         `json:"error,omitempty"`
	Kind            string         `json:"kind,omitempty"`
	Message         string         `json:"message,omitempty"`
	Retry           *IssuanceRetry `json:"retry,omitempty"`
	RetryAt         string         `json:"retry_at,omitempty"`
	State           string         `json:"state,omitempty"`
	VersionNumber   int64          `json:"version_number,omitempty"`
}

type RenewCertificateRequest struct {
	IdempotencyKey  string `json:"-"`
	AcknowledgeIPv6 bool   `json:"acknowledge_ipv6,omitempty"`
	ConfirmationKey string `json:"confirmation_key"`
	Revision        int64  `json:"revision"`
}

// RenewCertificate 续签原证书。
func (c *Client) RenewCertificate(ctx context.Context, certificateID string, body RenewCertificateRequest) (*RenewCertificateResult, error) {
	var out RenewCertificateResult
	meta, err := c.do(ctx, request{
		method:   "POST",
		path:     "/certificates/{id}/renew",
		segments: []string{certificateID},
		body:     body,
		key:      body.IdempotencyKey,
	}, &out)
	if err != nil {
		return nil, err
	}
	out.Metadata = meta
	return &out, nil
}

type GetOperationResult struct {
	Metadata      `json:"-"`
	CertificateID string         `json:"certificate_id,omitempty"`
	Code          string         `json:"code,omitempty"`
	Error         string         `json:"error,omitempty"`
	Kind          string         `json:"kind,omitempty"`
	Message       string         `json:"message,omitempty"`
	OperationID   string         `json:"operation_id,omitempty"`
	Retry         *IssuanceRetry `json:"retry,omitempty"`
	RetryAt       string         `json:"retry_at,omitempty"`
	State         string         `json:"state,omitempty"`
	TaskID        string         `json:"task_id,omitempty"`
	TaskSource    string         `json:"task_source,omitempty"`
	VersionNumber int64          `json:"version_number,omitempty"`
}

// GetOperation 按操作号查结果。
func (c *Client) GetOperation(ctx context.Context, operationID string) (*GetOperationResult, error) {
	var out GetOperationResult
	meta, err := c.do(ctx, request{
		method:   "GET",
		path:     "/operations/{operation}",
		segments: []string{operationID},
	}, &out)
	if err != nil {
		return nil, err
	}
	out.Metadata = meta
	return &out, nil
}

type ListDeliverableCertificatesResult struct {
	Metadata     `json:"-"`
	Certificates []map[string]interface{} `json:"certificates,omitempty"`
	HasMore      bool                     `json:"has_more,omitempty"`
	NextOffset   int64                    `json:"next_offset,omitempty"`
}

type ListDeliverableCertificatesOptions struct {
	Limit  int64 `json:"limit,omitempty"`
	Offset int64 `json:"offset,omitempty"`
}

// ListDeliverableCertificates 列出可拉取的证书。
func (c *Client) ListDeliverableCertificates(ctx context.Context, options ListDeliverableCertificatesOptions) (*ListDeliverableCertificatesResult, error) {
	query := url.Values{}
	if options.Limit != 0 {
		query.Set("limit", strconv.FormatInt(options.Limit, 10))
	}
	if options.Offset != 0 {
		query.Set("offset", strconv.FormatInt(options.Offset, 10))
	}
	var out ListDeliverableCertificatesResult
	meta, err := c.do(ctx, request{
		method: "GET",
		path:   "/delivery/certificates",
		query:  query,
	}, &out)
	if err != nil {
		return nil, err
	}
	out.Metadata = meta
	return &out, nil
}

// DownloadLatest 下载最新 PEM。
func (c *Client) DownloadLatest(ctx context.Context, certificateID string, target io.Writer, etag string) (*Metadata, error) {
	meta, err := c.do(ctx, request{
		method:   "GET",
		path:     "/certificates/{id}/latest.zip",
		mode:     "latest",
		segments: []string{certificateID},
		target:   target,
		etag:     etag,
	}, nil)
	if err != nil {
		return nil, err
	}
	return &meta, nil
}

// HeadLatest 检查最新版本。
func (c *Client) HeadLatest(ctx context.Context, certificateID string, etag string) (*Metadata, error) {
	meta, err := c.do(ctx, request{
		method:   "HEAD",
		path:     "/certificates/{id}/latest.zip",
		mode:     "head",
		segments: []string{certificateID},
		etag:     etag,
	}, nil)
	if err != nil {
		return nil, err
	}
	return &meta, nil
}

// DownloadVersion 下载指定版本。
func (c *Client) DownloadVersion(ctx context.Context, certificateID string, version int64, target io.Writer, format string) (*Metadata, error) {
	if version < 1 {
		return nil, fmt.Errorf("version must be positive")
	}
	query := url.Values{}
	if format != "" {
		query.Set("format", format)
	}
	meta, err := c.do(ctx, request{
		method:   "GET",
		path:     "/certificates/{id}/versions/{version}/download",
		mode:     "download",
		segments: []string{certificateID, "v" + strconv.FormatInt(version, 10)},
		target:   target,
		query:    query,
	}, nil)
	if err != nil {
		return nil, err
	}
	return &meta, nil
}

type RevokeVersionResult struct {
	Metadata      `json:"-"`
	OperationID   string              `json:"operation_id,omitempty"`
	Version       *CertificateVersion `json:"version,omitempty"`
	CertificateID string              `json:"certificate_id,omitempty"`
	Code          string              `json:"code,omitempty"`
	Error         string              `json:"error,omitempty"`
	Kind          string              `json:"kind,omitempty"`
	Message       string              `json:"message,omitempty"`
	Retry         *IssuanceRetry      `json:"retry,omitempty"`
	RetryAt       string              `json:"retry_at,omitempty"`
	State         string              `json:"state,omitempty"`
	TaskID        string              `json:"task_id,omitempty"`
	TaskSource    string              `json:"task_source,omitempty"`
	VersionNumber int64               `json:"version_number,omitempty"`
}

type RevokeVersionRequest struct {
	IdempotencyKey string `json:"-"`
	Confirmed      bool   `json:"confirmed"`
	ExpectedLatest *bool  `json:"expected_latest,omitempty"`
	Reason         int64  `json:"reason"`
}

// RevokeVersion 吊销指定版本。
func (c *Client) RevokeVersion(ctx context.Context, certificateID string, version int64, body RevokeVersionRequest) (*RevokeVersionResult, error) {
	if version < 1 {
		return nil, fmt.Errorf("version must be positive")
	}
	var out RevokeVersionResult
	meta, err := c.do(ctx, request{
		method:   "POST",
		path:     "/certificates/{id}/versions/{version}/revoke",
		segments: []string{certificateID, "v" + strconv.FormatInt(version, 10)},
		body:     body,
		key:      body.IdempotencyKey,
	}, &out)
	if err != nil {
		return nil, err
	}
	out.Metadata = meta
	return &out, nil
}

type DeleteCertificateResult struct {
	Metadata      `json:"-"`
	Message       string         `json:"message,omitempty"`
	OperationID   string         `json:"operation_id,omitempty"`
	CertificateID string         `json:"certificate_id,omitempty"`
	Code          string         `json:"code,omitempty"`
	Error         string         `json:"error,omitempty"`
	Kind          string         `json:"kind,omitempty"`
	Retry         *IssuanceRetry `json:"retry,omitempty"`
	RetryAt       string         `json:"retry_at,omitempty"`
	State         string         `json:"state,omitempty"`
	TaskID        string         `json:"task_id,omitempty"`
	TaskSource    string         `json:"task_source,omitempty"`
	VersionNumber int64          `json:"version_number,omitempty"`
}

type DeleteCertificateRequest struct {
	IdempotencyKey string `json:"-"`
	Confirmed      bool   `json:"confirmed"`
}

// DeleteCertificate 删除符合条件的证书。
func (c *Client) DeleteCertificate(ctx context.Context, certificateID string, body DeleteCertificateRequest) (*DeleteCertificateResult, error) {
	var out DeleteCertificateResult
	meta, err := c.do(ctx, request{
		method:   "DELETE",
		path:     "/certificates/{id}",
		segments: []string{certificateID},
		body:     body,
		key:      body.IdempotencyKey,
	}, &out)
	if err != nil {
		return nil, err
	}
	out.Metadata = meta
	return &out, nil
}
