package client

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/google/uuid"
)

type UploadResponse struct {
	FileID            uuid.UUID `json:"file_id"`
	Message           string    `json:"message"`
	ReplicasProcessed int       `json:"replicas_processed"`
}

type StorageErrorResponse struct {
	Error   string `json:"error"`
	Details string `json:"details,omitempty"`
}

type BucketInfo struct {
	ID           uuid.UUID `json:"id"`
	AppID        uuid.UUID `json:"app_id"`
	Name         string    `json:"name"`
	ProviderType string    `json:"provider_type"`
	Config       string    `json:"config"`
	IsDefault    bool      `json:"is_default"`
	Cipher       bool      `json:"cipher"`
	TotalSize    int64     `json:"total_size"`
}

type StorageClient interface {
	UploadFile(ctx context.Context, fileReader io.Reader, filename, contentType string) (*UploadResponse, error)
	BuildViewURL(fileID uuid.UUID) string
	ViewFile(ctx context.Context, fileID uuid.UUID) (io.ReadCloser, string, error)
	DownloadFile(ctx context.Context, fileID uuid.UUID) (io.ReadCloser, string, error)
	GetBucketInfo(ctx context.Context, bucketID uuid.UUID) (*BucketInfo, error)
}

type storageClient struct {
	baseURL    string
	apiKey     string
	apiSecret  string
	bucketName string
	httpClient *http.Client
}

func NewStorageClient(baseURL, apiKey, apiSecret, bucketName string) StorageClient {
	return &storageClient{
		baseURL:    baseURL,
		apiKey:     apiKey,
		apiSecret:  apiSecret,
		bucketName: bucketName,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

func (s *storageClient) setAuthHeaders(req *http.Request) {
	req.Header.Set("X-API-Key", s.apiKey)
	req.Header.Set("X-API-Secret", s.apiSecret)
}

func (s *storageClient) BuildViewURL(fileID uuid.UUID) string {
	return fmt.Sprintf("%s/api/v1/storage/files/view/%s", s.baseURL, fileID)
}

func (s *storageClient) UploadFile(ctx context.Context, fileReader io.Reader, filename, contentType string) (*UploadResponse, error) {
	endpoint := fmt.Sprintf("%s/api/v1/storage/files/upload", s.baseURL)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, fileReader)
	if err != nil {
		return nil, fmt.Errorf("failed to create upload request: %w", err)
	}

	s.setAuthHeaders(req)
	req.Header.Set("X-Bucket-Name", s.bucketName)
	req.Header.Set("X-Original-Filename", filename)
	req.Header.Set("Content-Type", contentType)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("upload request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		var errResp StorageErrorResponse
		_ = json.NewDecoder(resp.Body).Decode(&errResp)
		return nil, fmt.Errorf("upload failed with status %d: %s", resp.StatusCode, errResp.Error)
	}

	var uploadResp UploadResponse
	if err := json.NewDecoder(resp.Body).Decode(&uploadResp); err != nil {
		return nil, fmt.Errorf("failed to decode upload response: %w", err)
	}

	return &uploadResp, nil
}

func (s *storageClient) FetchFileContent(ctx context.Context, action string, fileID uuid.UUID) (io.ReadCloser, string, error) {
	if action != "view" && action != "download" {
		return nil, "", fmt.Errorf("invalid action: %s. Use 'view' or 'download'", action)
	}

	endpoint := fmt.Sprintf("%s/api/v1/storage/files/%s/%s", s.baseURL, action, fileID)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, "", fmt.Errorf("failed to create request: %w", err)
	}

	s.setAuthHeaders(req)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("network request failed: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		defer resp.Body.Close()
		var errResp StorageErrorResponse
		_ = json.NewDecoder(resp.Body).Decode(&errResp)
		return nil, "", fmt.Errorf("storage error [%d]: %s", resp.StatusCode, errResp.Error)
	}

	contentType := resp.Header.Get("Content-Type")
	return resp.Body, contentType, nil
}

func (s *storageClient) ViewFile(ctx context.Context, fileID uuid.UUID) (io.ReadCloser, string, error) {
	return s.FetchFileContent(ctx, "view", fileID)
}

func (s *storageClient) DownloadFile(ctx context.Context, fileID uuid.UUID) (io.ReadCloser, string, error) {
	return s.FetchFileContent(ctx, "download", fileID)
}

func (s *storageClient) GetBucketInfo(ctx context.Context, bucketID uuid.UUID) (*BucketInfo, error) {
	endpoint := fmt.Sprintf("%s/api/v1/storage/admin/buckets/%s", s.baseURL, bucketID)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	s.setAuthHeaders(req)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("bucket info request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("get bucket failed with status %d", resp.StatusCode)
	}

	var bucket BucketInfo
	if err := json.NewDecoder(resp.Body).Decode(&bucket); err != nil {
		return nil, fmt.Errorf("failed to decode bucket info: %w", err)
	}

	return &bucket, nil
}
