// Package matches fetches professional matches and imports their HLTV demo archives.
// It has no dependency on Wails or application state.
package matches

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"cs2-highlight-tool-v2/internal/download"
	"golang.org/x/net/publicsuffix"
)

const (
	ListURL          = "https://cs2.snowblog.xyz/matches"
	PageSize         = 10
	ProgressPrefix   = "match_import_"
	browserUserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36"
)

type MatchItem struct {
	MatchID   int64  `json:"match_id"`
	URL       string `json:"url"`
	Team1     string `json:"team1"`
	Team2     string `json:"team2"`
	Score     string `json:"score"`
	Winner    string `json:"winner"`
	Event     string `json:"event"`
	MatchDate string `json:"match_date"`
	MatchTime string `json:"match_time"`
	DemoLink  string `json:"demo_link"`
}

type MatchListResult struct {
	Data       []MatchItem `json:"data"`
	Page       int         `json:"page"`
	Size       int         `json:"size"`
	Total      int         `json:"total"`
	TotalPages int         `json:"totalPages"`
	HasNext    bool        `json:"hasNext"`
}

type ImportRequest struct {
	MatchID  int64  `json:"match_id"`
	DemoLink string `json:"demo_link"`
	MatchURL string `json:"match_url"`
}

// Client keeps transport dependencies per instance so tests cannot change other imports.
type Client struct {
	endpoint     string
	httpClient   *http.Client
	downloadFile func(context.Context, string, string, string, download.ProgressFunc) error
	extract      func(context.Context, string, string) ([]string, error)
}

func NewClient() *Client {
	client := download.NewHTTPClient()
	// Only the match source opts into HTTP/2. Other downloads keep their
	// existing transport policy. Resolution and RAR transfer share this client.
	client.Transport.(*http.Transport).ForceAttemptHTTP2 = true
	client.Jar, _ = cookiejar.New(&cookiejar.Options{PublicSuffixList: publicsuffix.List})
	c := &Client{endpoint: ListURL, httpClient: client, extract: extractDemos}
	c.downloadFile = c.downloadArchive
	return c
}

func (c *Client) List(ctx context.Context, page int) (*MatchListResult, error) {
	defer c.httpClient.CloseIdleConnections()
	if page < 1 {
		page = 1
	}
	u, err := url.Parse(c.endpoint)
	if err != nil {
		return nil, err
	}
	q := u.Query()
	q.Set("pages", strconv.Itoa(page))
	q.Set("size", strconv.Itoa(PageSize))
	u.RawQuery = q.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	client := *c.httpClient
	client.Timeout = 25 * time.Second
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("获取比赛列表失败: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("获取比赛列表失败（HTTP %d）", resp.StatusCode)
	}
	var result MatchListResult
	if err := json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&result); err != nil {
		return nil, fmt.Errorf("解析比赛列表失败: %w", err)
	}
	if result.Data == nil {
		result.Data = make([]MatchItem, 0)
	}
	if result.Page < 1 {
		result.Page = page
	}
	if result.Size < 1 {
		result.Size = PageSize
	}
	return &result, nil
}

var demoLinkPath = regexp.MustCompile(`^/download/demo/[1-9][0-9]*$`)

func ValidateRequest(request ImportRequest) (ImportRequest, error) {
	if request.MatchID <= 0 {
		return request, fmt.Errorf("比赛 ID 无效")
	}
	u, err := url.Parse(strings.TrimSpace(request.DemoLink))
	if err != nil || !isHLTVPage(u) || !demoLinkPath.MatchString(u.Path) || u.RawQuery != "" || u.Fragment != "" {
		return request, fmt.Errorf("比赛 Demo 链接无效，请刷新比赛列表后重试")
	}
	request.DemoLink = u.String()
	ref, err := url.Parse(strings.TrimSpace(request.MatchURL))
	prefix := "/matches/" + strconv.FormatInt(request.MatchID, 10) + "/"
	if err != nil || !isHLTVPage(ref) || !strings.HasPrefix(ref.Path, prefix) || ref.RawQuery != "" || ref.Fragment != "" {
		return request, fmt.Errorf("比赛页面链接无效，请刷新比赛列表后重试")
	}
	request.MatchURL = ref.String()
	return request, nil
}

func isHLTVPage(u *url.URL) bool {
	return u != nil && u.Scheme == "https" && u.User == nil && (u.Host == "www.hltv.org" || u.Host == "hltv.org")
}

// resolveDemoURL follows get_demo_url.py's GET/Location flow, preserving the
// navigation context and cookies for the subsequent archive transfer.
func (c *Client) resolveDemoURL(ctx context.Context, request ImportRequest) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, request.DemoLink, nil)
	if err != nil {
		return "", err
	}
	setNavigationHeaders(req, request.MatchURL)
	client := *c.httpClient
	client.Timeout = 25 * time.Second
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("获取比赛 Demo 下载地址失败: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusForbidden {
		return "", cloudflareError()
	}
	switch resp.StatusCode {
	case 301, 302, 303, 307, 308:
	default:
		return "", fmt.Errorf("HLTV 未返回 Demo 下载重定向（HTTP %d）", resp.StatusCode)
	}
	location := strings.TrimSpace(resp.Header.Get("Location"))
	if location == "" {
		return "", fmt.Errorf("HLTV 下载重定向缺少 Location")
	}
	base, _ := url.Parse(request.DemoLink)
	target, err := base.Parse(location)
	// Only HLTV's HTTPS demo hosts are valid, not arbitrary remote/local URLs.
	if err != nil || !isArchiveURL(target) {
		return "", fmt.Errorf("HLTV 返回了无效的 RAR 下载地址")
	}
	return target.String(), nil
}

func archiveRedirectPolicy(req *http.Request, via []*http.Request) error {
	if len(via) >= 10 || !isArchiveURL(req.URL) {
		return fmt.Errorf("比赛 Demo 下载重定向地址不受信任")
	}
	return nil
}

func isArchiveURL(target *url.URL) bool {
	return target != nil && target.Scheme == "https" && target.User == nil && target.Port() == "" &&
		(target.Hostname() == "hltv.org" || strings.HasSuffix(target.Hostname(), ".hltv.org")) &&
		strings.HasSuffix(strings.ToLower(target.Path), ".rar")
}
