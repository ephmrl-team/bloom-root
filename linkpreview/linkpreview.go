package linkpreview

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"runtime"
	"strings"
	"time"

	"golang.org/x/net/html"
)

const (
	maxHTMLBytes     = 1 << 20
	maxImageBytes    = 1 << 20
	androidUserAgent = "Mozilla/5.0 (Linux; Android 10; K) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/142.0.0.0 Mobile Safari/537.36"
	iosUserAgent     = "Mozilla/5.0 (iPhone; CPU iPhone OS 18_5 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.5 Mobile/15E148 Safari/604.1"
	macUserAgent     = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/142.0.0.0 Safari/537.36"
	windowsUserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/142.0.0.0 Safari/537.36"
)

var (
	urlPattern = regexp.MustCompile(`(?i)https?://[^\s<>"'` + "`" + `]+`)
	httpClient = &http.Client{Timeout: 10 * time.Second}
)

type Metadata struct {
	URL         string
	Title       string
	Description string
	SiteName    string
	ImageURL    string
}

func ExtractURLs(text string, limit int) []string {
	if limit <= 0 {
		limit = 5
	}
	seen := make(map[string]bool)
	var urls []string
	for _, match := range urlPattern.FindAllString(text, -1) {
		value := strings.TrimRight(strings.TrimSpace(match), ".,;:!?'\"")
		for strings.HasSuffix(value, ")") && strings.Count(value, ")") > strings.Count(value, "(") {
			value = strings.TrimSuffix(value, ")")
		}
		target, err := parseURL(value)
		if err != nil {
			continue
		}
		key := target.String()
		if seen[key] {
			continue
		}
		seen[key] = true
		urls = append(urls, key)
		if len(urls) >= limit {
			break
		}
	}
	return urls
}

func Fetch(ctx context.Context, rawURL string) (*Metadata, error) {
	target, err := parseURL(rawURL)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", browserUserAgent())
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/webp,image/png,image/jpeg,image/gif,*/*;q=0.8")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")
	req.Header.Set("Upgrade-Insecure-Requests", "1")

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, errors.New("link preview request failed with status " + resp.Status)
	}

	finalURL := resp.Request.URL
	metadata := &Metadata{
		URL:      finalURL.String(),
		SiteName: strings.TrimPrefix(strings.ToLower(finalURL.Hostname()), "www."),
	}
	contentType := strings.ToLower(strings.TrimSpace(strings.Split(resp.Header.Get("Content-Type"), ";")[0]))
	if strings.HasPrefix(contentType, "image/") {
		if supportedImage(contentType) != "" {
			metadata.ImageURL = metadata.URL
		}
		return metadata, nil
	}
	if contentType != "" && contentType != "text/html" && contentType != "application/xhtml+xml" {
		return metadata, nil
	}
	body, err := readLimited(resp.Body, maxHTMLBytes)
	if err != nil {
		return nil, err
	}
	parseHTMLMetadata(body, finalURL, metadata)
	return metadata, nil
}

func DownloadImage(ctx context.Context, rawURL string) ([]byte, string, error) {
	target, err := parseURL(rawURL)
	if err != nil {
		return nil, "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target.String(), nil)
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("User-Agent", browserUserAgent())
	req.Header.Set("Accept", "image/webp,image/png,image/jpeg,image/gif,*/*;q=0.8")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, "", errors.New("link preview image request failed with status " + resp.Status)
	}
	body, err := readLimited(resp.Body, maxImageBytes)
	if err != nil {
		return nil, "", err
	}
	imageType := supportedImage(strings.ToLower(strings.TrimSpace(strings.Split(http.DetectContentType(body), ";")[0])))
	if len(body) == 0 || imageType == "" {
		return nil, "", errors.New("unsupported link preview image")
	}
	return body, imageType, nil
}

func parseHTMLMetadata(body []byte, pageURL *url.URL, metadata *Metadata) {
	tokenizer := html.NewTokenizer(bytes.NewReader(body))
	meta := make(map[string]string)
	var title strings.Builder
	inTitle := false
	for {
		tokenType := tokenizer.Next()
		if tokenType == html.ErrorToken {
			break
		}
		token := tokenizer.Token()
		switch tokenType {
		case html.StartTagToken, html.SelfClosingTagToken:
			switch strings.ToLower(token.Data) {
			case "title":
				inTitle = tokenType == html.StartTagToken
			case "meta":
				key := strings.ToLower(attrValue(token, "property", "name"))
				value := attrValue(token, "content")
				if key != "" && value != "" {
					if _, ok := meta[key]; !ok {
						meta[key] = value
					}
				}
			}
		case html.TextToken:
			if inTitle {
				title.WriteString(token.Data)
			}
		case html.EndTagToken:
			if strings.EqualFold(token.Data, "title") {
				inTitle = false
			}
		}
	}

	metadata.Title = cleanText(firstNonEmpty(meta["og:title"], meta["twitter:title"], title.String()), 300)
	metadata.Description = cleanText(firstNonEmpty(meta["og:description"], meta["twitter:description"], meta["description"]), 1000)
	metadata.SiteName = cleanText(firstNonEmpty(meta["og:site_name"], meta["twitter:site"], metadata.SiteName), 100)
	image := firstNonEmpty(meta["og:image"], meta["og:image:url"], meta["og:image:secure_url"], meta["twitter:image"], meta["twitter:image:src"])
	if image == "" {
		return
	}
	if resolved, err := pageURL.Parse(strings.TrimSpace(image)); err == nil && resolved.Host != "" {
		metadata.ImageURL = resolved.String()
	}
}

func browserUserAgent() string {
	switch runtime.GOOS {
	case "android":
		return androidUserAgent
	case "ios":
		return iosUserAgent
	case "darwin":
		return macUserAgent
	default:
		return windowsUserAgent
	}
}

func parseURL(raw string) (*url.URL, error) {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || parsed.Host == "" {
		return nil, errors.New("invalid link preview url")
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "http" && scheme != "https" {
		return nil, errors.New("invalid link preview url")
	}
	return parsed, nil
}

func supportedImage(value string) string {
	switch value {
	case "image/jpeg", "image/jpg", "image/pjpeg":
		return "image/jpeg"
	case "image/png":
		return "image/png"
	case "image/gif":
		return "image/gif"
	case "image/webp":
		return "image/webp"
	default:
		return ""
	}
}

func readLimited(reader io.Reader, limit int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(reader, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, errors.New("link preview response is too large")
	}
	return data, nil
}

func attrValue(token html.Token, names ...string) string {
	for _, name := range names {
		for _, attribute := range token.Attr {
			if strings.EqualFold(attribute.Key, name) {
				if value := strings.TrimSpace(attribute.Val); value != "" {
					return value
				}
			}
		}
	}
	return ""
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			return trimmed
		}
	}
	return ""
}

func cleanText(value string, limit int) string {
	cleaned := strings.Join(strings.Fields(value), " ")
	runes := []rune(cleaned)
	if len(runes) <= limit {
		return cleaned
	}
	return string(runes[:limit]) + "…"
}
