package downloader

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/j75689/goscraper/internal/config"
	"github.com/j75689/goscraper/internal/logger"
)

// Downloader handles HTTP requests
type Downloader struct {
	client *http.Client
}

// New creates a new Downloader with default settings
func New() *Downloader {
	return &Downloader{
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Download executes the HTTP GET request for a given task, returning the body, content-type, and an error
func (d *Downloader) Download(ctx context.Context, task config.TaskConfig, globalHeaders map[string]string) ([]byte, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, task.URL, nil)
	if err != nil {
		return nil, "", fmt.Errorf("failed to create request: %w", err)
	}

	// 1. Apply Global Headers
	for k, v := range globalHeaders {
		req.Header.Set(k, v)
	}

	// 2. Apply Task-specific Headers (these override global headers)
	for k, v := range task.Headers {
		req.Header.Set(k, v)
	}

	// Default User-Agent if not set
	if req.Header.Get("User-Agent") == "" {
		req.Header.Set("User-Agent", "GopherScraper/1.0")
	}

	if logger.Verbosity >= 3 {
		logger.Log.Tracew("Executing HTTP request", "method", req.Method, "task_id", task.TaskID, "url", task.URL, "headers", req.Header)
	} else if logger.Verbosity >= 2 {
		logger.Log.Debugw("Executing HTTP request", "task_id", task.TaskID, "url", task.URL, "headers_count", len(req.Header))
	}

	resp, err := d.client.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("http request failed: %w", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, "", fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "", fmt.Errorf("failed to read response body: %w", err)
	}

	contentType := resp.Header.Get("Content-Type")

	if logger.Verbosity >= 3 {
		logger.Log.Tracew("HTTP response received", "task_id", task.TaskID, "status", resp.StatusCode, "content_type", contentType, "body_length", len(body), "raw_body", string(body))
	}

	return body, contentType, nil
}
