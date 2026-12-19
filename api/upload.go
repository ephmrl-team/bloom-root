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

	for name, value := range headers {
		if strings.EqualFold(name, "Host") {
			req.Host = value
			continue
		}
		req.Header.Set(name, value)
	}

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
