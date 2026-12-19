package api

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/ephmrl-team/bloom-root/logger"
)

const defaultTransferTimeout = 30 * time.Minute

type progressReader struct {
	reader   io.Reader
	total    int64
	read     int64
	progress func(received, total int64)
}

func (p *progressReader) Read(buffer []byte) (int, error) {
	n, err := p.reader.Read(buffer)
	if n > 0 {
		p.read += int64(n)
		if p.progress != nil {
			p.progress(p.read, p.total)
		}
	}
	return n, err
}

type progressReadCloser struct {
	io.ReadCloser
	total    int64
	read     int64
	progress func(received, total int64)
}

func (p *progressReadCloser) Read(buffer []byte) (int, error) {
	n, err := p.ReadCloser.Read(buffer)
	if n > 0 {
		p.read += int64(n)
		if p.progress != nil {
			p.progress(p.read, p.total)
		}
	}
	return n, err
}

type cancelReadCloser struct {
	io.ReadCloser
	cancel context.CancelFunc
}

func (c *cancelReadCloser) Close() error {
	err := c.ReadCloser.Close()
	if c.cancel != nil {
		c.cancel()
	}
	return err
}

func applyUploadHeaders(req *http.Request, headers map[string]string) {
	for name, value := range headers {
		if strings.EqualFold(name, "Host") {
			req.Host = value
			continue
		}
		if strings.EqualFold(name, "Content-Length") {
			continue
		}
		req.Header.Set(name, value)
	}
}

func (c *Client) Upload(ctx context.Context, method, rawURL string, headers map[string]string, data []byte) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if _, ok := ctx.Deadline(); !ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, defaultRequestTimeout)
		defer cancel()
	}

	if method == "" {
		method = http.MethodPut
	}

	req, err := http.NewRequestWithContext(ctx, method, rawURL, bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("invalid upload request: %w", err)
	}

	applyUploadHeaders(req, headers)

	startedAt := time.Now()
	httpClient := &http.Client{Transport: c.httpClient.Transport()}
	resp, err := httpClient.Do(req)
	if err != nil {
		logger.Error("api", "upload failed", "method", method, "duration", time.Since(startedAt), "error", err)
		return fmt.Errorf("network error: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		message := strings.TrimSpace(string(body))
		logger.Warn("api", "upload failed", "method", method, "status", resp.StatusCode, "duration", time.Since(startedAt))
		if message != "" {
			return fmt.Errorf("http error %d: %s", resp.StatusCode, message)
		}
		return fmt.Errorf("http error %d", resp.StatusCode)
	}

	logger.Info("api", "upload completed", "method", method, "status", resp.StatusCode, "duration", time.Since(startedAt))

	return nil
}

func (c *Client) UploadStream(ctx context.Context, method, rawURL string, headers map[string]string, body io.Reader, contentLength int64, progress func(received, total int64)) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if _, ok := ctx.Deadline(); !ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, defaultTransferTimeout)
		defer cancel()
	}

	if method == "" {
		method = http.MethodPut
	}

	var reader io.Reader = body
	if progress != nil {
		reader = &progressReader{reader: body, total: contentLength, progress: progress}
	}

	req, err := http.NewRequestWithContext(ctx, method, rawURL, reader)
	if err != nil {
		return fmt.Errorf("invalid upload request: %w", err)
	}
	if contentLength >= 0 {
		req.ContentLength = contentLength
	}

	applyUploadHeaders(req, headers)

	startedAt := time.Now()
	httpClient := &http.Client{Transport: c.httpClient.Transport()}
	resp, err := httpClient.Do(req)
	if err != nil {
		logger.Error("api", "upload failed", "method", method, "duration", time.Since(startedAt), "error", err)
		return fmt.Errorf("network error: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		errorBody, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		message := strings.TrimSpace(string(errorBody))
		logger.Warn("api", "upload failed", "method", method, "status", resp.StatusCode, "duration", time.Since(startedAt))
		if message != "" {
			return fmt.Errorf("http error %d: %s", resp.StatusCode, message)
		}
		return fmt.Errorf("http error %d", resp.StatusCode)
	}

	logger.Info("api", "upload completed", "method", method, "status", resp.StatusCode, "duration", time.Since(startedAt))

	return nil
}

func (c *Client) DownloadStream(ctx context.Context, rawURL string, headers map[string]string, progress func(received, total int64)) (io.ReadCloser, int64, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	var cancel context.CancelFunc
	if _, ok := ctx.Deadline(); !ok {
		ctx, cancel = context.WithTimeout(ctx, defaultTransferTimeout)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		if cancel != nil {
			cancel()
		}
		return nil, 0, fmt.Errorf("invalid download request: %w", err)
	}
	applyUploadHeaders(req, headers)

	startedAt := time.Now()
	httpClient := &http.Client{Transport: c.httpClient.Transport()}
	resp, err := httpClient.Do(req)
	if err != nil {
		if cancel != nil {
			cancel()
		}
		logger.Error("api", "download failed", "duration", time.Since(startedAt), "error", err)
		return nil, 0, fmt.Errorf("network error: %w", err)
	}

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		errorBody, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		resp.Body.Close()
		if cancel != nil {
			cancel()
		}
		message := strings.TrimSpace(string(errorBody))
		logger.Warn("api", "download failed", "status", resp.StatusCode, "duration", time.Since(startedAt))
		if message != "" {
			return nil, 0, fmt.Errorf("http error %d: %s", resp.StatusCode, message)
		}
		return nil, 0, fmt.Errorf("http error %d", resp.StatusCode)
	}

	var body io.ReadCloser = resp.Body
	if progress != nil {
		body = &progressReadCloser{ReadCloser: body, total: resp.ContentLength, progress: progress}
	}
	if cancel != nil {
		body = &cancelReadCloser{ReadCloser: body, cancel: cancel}
	}

	logger.Info("api", "download started", "status", resp.StatusCode, "content_length", resp.ContentLength, "duration", time.Since(startedAt))

	return body, resp.ContentLength, nil
}
