package matches

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"cs2-highlight-tool-v2/internal/download"
)

func setArchiveHeaders(req *http.Request, referer string) {
	req.Header.Set("User-Agent", browserUserAgent)
	req.Header.Set("Referer", referer)
	req.Header.Set("Accept", "*/*")
}

// The download entry is a page navigation, not a bare file GET. Preserve that
// request context when the server establishes the session's cookies.
func setNavigationHeaders(req *http.Request, referer string) {
	setArchiveHeaders(req, referer)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")
	req.Header.Set("Upgrade-Insecure-Requests", "1")
	req.Header.Set("Sec-Fetch-Dest", "document")
	req.Header.Set("Sec-Fetch-Mode", "navigate")
	req.Header.Set("Sec-Fetch-Site", "same-site")
	req.Header.Set("Sec-Fetch-User", "?1")
	req.Header.Set("Sec-CH-UA", `"Chromium";v="158", "Google Chrome";v="158", "Not_A Brand";v="99"`)
	req.Header.Set("Sec-CH-UA-Mobile", "?0")
	req.Header.Set("Sec-CH-UA-Platform", `"Windows"`)
}

func cloudflareError() error {
	return fmt.Errorf("HLTV 拒绝请求（HTTP 403 / Cloudflare 验证），请稍后重试；工具不会自动打开外部浏览器")
}

func (c *Client) downloadArchive(ctx context.Context, rawURL, referer, target string, progress download.ProgressFunc) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return err
	}
	if !isArchiveURL(req.URL) {
		return fmt.Errorf("比赛 Demo 下载地址不受信任")
	}
	setArchiveHeaders(req, referer)
	// Copy only request-specific policy. Transport and Jar stay shared with
	// resolution; no short overall timeout is applied to a multi-GB download.
	client := *c.httpClient
	client.Timeout = 0
	client.CheckRedirect = func(next *http.Request, via []*http.Request) error {
		if err := archiveRedirectPolicy(next, via); err != nil {
			return err
		}
		setArchiveHeaders(next, referer)
		return nil
	}
	err = download.FileWithRequestContext(ctx, &client, req, target, progress)
	var statusErr *download.HTTPStatusError
	if errors.As(err, &statusErr) && statusErr.StatusCode == http.StatusForbidden {
		return cloudflareError()
	}
	return err
}
