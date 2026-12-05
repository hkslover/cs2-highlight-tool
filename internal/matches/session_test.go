package matches

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"cs2-highlight-tool-v2/internal/download"
)

func TestImportPreservesNavigationSessionAcrossArchiveRedirects(t *testing.T) {
	c := NewClient()
	archive := testArchive()
	var visited []string
	c.httpClient.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		visited = append(visited, r.URL.Hostname())
		if r.Header.Get("User-Agent") != browserUserAgent || r.Header.Get("Referer") != matchRequest().MatchURL {
			t.Fatal("request lost consistent UA/Referer")
		}
		header := make(http.Header)
		status, data := http.StatusFound, []byte(nil)
		switch r.URL.Hostname() {
		case "www.hltv.org":
			for key, want := range map[string]string{
				"Sec-Fetch-Mode": "navigate", "Sec-Fetch-Dest": "document", "Sec-Fetch-Site": "same-site",
				"Sec-Fetch-User": "?1", "Sec-CH-UA-Platform": `"Windows"`, "Sec-CH-UA-Mobile": "?0",
				"Accept-Language": "en-US,en;q=0.9", "Upgrade-Insecure-Requests": "1",
			} {
				if r.Header.Get(key) != want {
					t.Errorf("navigation header %s missing", key)
				}
			}
			if !strings.Contains(r.Header.Get("Accept"), "text/html") || !strings.Contains(r.Header.Get("Sec-CH-UA"), `"Chromium";v="158"`) {
				t.Fatal("missing navigation Accept/client hints")
			}
			deadline, ok := r.Context().Deadline()
			if !ok || time.Until(deadline) > 26*time.Second {
				t.Fatal("resolver has no bounded timeout")
			}
			header.Set("Location", "https://r2-demos.hltv.org/demos/start.rar")
			header.Add("Set-Cookie", "match_session=test-only; Domain=hltv.org; Path=/; Secure; HttpOnly")
			header.Add("Set-Cookie", "page_only=test-only; Path=/; Secure")
		case "r2-demos.hltv.org", "cdn.hltv.org":
			if _, err := r.Cookie("match_session"); err != nil {
				t.Fatal("archive lost resolver session cookie")
			}
			if _, err := r.Cookie("page_only"); err == nil {
				t.Fatal("host-only page cookie leaked to archive")
			}
			if r.Header.Get("Accept") != "*/*" || r.Header.Get("Sec-Fetch-Mode") != "" {
				t.Fatal("archive did not keep file request headers")
			}
			if _, ok := r.Context().Deadline(); ok {
				t.Fatal("archive inherited the short resolver timeout")
			}
			if r.URL.Hostname() == "r2-demos.hltv.org" {
				header.Set("Location", "https://cdn.hltv.org/demos/final.rar")
			} else {
				status, data = http.StatusOK, archive
			}
		default:
			t.Fatal("unexpected network destination")
		}
		return &http.Response{StatusCode: status, Header: header, Body: io.NopCloser(bytes.NewReader(data)), ContentLength: int64(len(data)), Request: r}, nil
	})
	paths, err := c.Import(context.Background(), matchRequest(), t.TempDir(), nil)
	if err != nil || len(paths) != 2 {
		t.Fatalf("demos=%d err=%v", len(paths), err)
	}
	if strings.Join(visited, ",") != "www.hltv.org,r2-demos.hltv.org,cdn.hltv.org" {
		t.Fatalf("visited=%v", visited)
	}
}

func TestMatchSessionIsolationAndPublicSuffix(t *testing.T) {
	first, second := NewClient(), NewClient()
	defer first.httpClient.CloseIdleConnections()
	defer second.httpClient.CloseIdleConnections()
	u, _ := url.Parse("https://www.hltv.org/")
	first.httpClient.Jar.SetCookies(u, []*http.Cookie{{Name: "session", Value: "test-only", Domain: "hltv.org", Path: "/", Secure: true}})
	if len(first.httpClient.Jar.Cookies(u)) != 1 || len(second.httpClient.Jar.Cookies(u)) != 0 {
		t.Fatal("cookie sessions are not instance-local")
	}
	first.httpClient.Jar.SetCookies(u, []*http.Cookie{{Name: "invalid", Value: "test-only", Domain: "org", Path: "/", Secure: true}})
	other, _ := url.Parse("https://example.org/")
	if len(first.httpClient.Jar.Cookies(other)) != 0 {
		t.Fatal("public-suffix cookie accepted")
	}
	transport := first.httpClient.Transport.(*http.Transport)
	if first.httpClient.Timeout != 0 || !transport.ForceAttemptHTTP2 || transport.ResponseHeaderTimeout == 0 || transport.TLSHandshakeTimeout == 0 {
		t.Fatal("missing source-specific transport policy or an unwanted total download timeout")
	}
}

func TestArchiveRejectsUntrustedInitialAndRedirectURLs(t *testing.T) {
	for _, initial := range []bool{true, false} {
		t.Run(map[bool]string{true: "initial", false: "redirect"}[initial], func(t *testing.T) {
			c := NewClient()
			calls := 0
			c.httpClient.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
				calls++
				return &http.Response{StatusCode: http.StatusFound, Header: http.Header{"Location": {"https://untrusted.test/archive.rar"}}, Body: io.NopCloser(strings.NewReader("")), Request: r}, nil
			})
			raw := "https://demo.hltv.org/archive.rar"
			if initial {
				raw = "https://untrusted.test/archive.rar"
			}
			target := filepath.Join(t.TempDir(), "demos.rar")
			err := c.downloadArchive(context.Background(), raw, matchRequest().MatchURL, target, nil)
			wantCalls := 1
			if initial {
				wantCalls = 0
			}
			if err == nil || calls != wantCalls {
				t.Fatalf("calls=%d err=%v", calls, err)
			}
			if _, err := os.Stat(target); !os.IsNotExist(err) {
				t.Fatal("failed policy left a file")
			}
		})
	}
}

func TestArchive403IsVisibleAndDoesNotLaunchBrowser(t *testing.T) {
	c := NewClient()
	c.httpClient.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusForbidden, Header: make(http.Header), Body: io.NopCloser(strings.NewReader("challenge")), Request: r}, nil
	})
	target := filepath.Join(t.TempDir(), "demos.rar")
	err := c.downloadArchive(context.Background(), "https://demo.hltv.org/archive.rar", matchRequest().MatchURL, target, nil)
	if err == nil || !strings.Contains(err.Error(), "Cloudflare") || strings.Contains(err.Error(), "手动下载") {
		t.Fatal("missing actionable in-app download error")
	}
	if _, err := os.Stat(target); !os.IsNotExist(err) {
		t.Fatal("403 saved as an archive")
	}
}

func TestArchiveCancellationRemovesPartialFile(t *testing.T) {
	c := NewClient()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c.httpClient.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: &cancelArchiveBody{cancel: cancel}, Request: r}, nil
	})
	target := filepath.Join(t.TempDir(), "demos.rar")
	err := c.downloadArchive(ctx, "https://demo.hltv.org/archive.rar", matchRequest().MatchURL, target, nil)
	if !errors.Is(err, download.ErrCanceled) {
		t.Fatalf("cancel err=%v", err)
	}
	if _, err := os.Stat(target); !os.IsNotExist(err) {
		t.Fatal("partial archive retained")
	}
}

type cancelArchiveBody struct{ cancel context.CancelFunc }

func (r *cancelArchiveBody) Read(p []byte) (int, error) { r.cancel(); return copy(p, "partial"), nil }
func (*cancelArchiveBody) Close() error                 { return nil }
