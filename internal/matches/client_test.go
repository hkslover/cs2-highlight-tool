package matches

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func matchRequest() ImportRequest {
	return ImportRequest{MatchID: 2400778, DemoLink: "https://www.hltv.org/download/demo/114434", MatchURL: "https://www.hltv.org/matches/2400778/team-vs-team"}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func resolverClient(t *testing.T, status int, location string) *Client {
	t.Helper()
	c := NewClient()
	c.httpClient.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.Header.Get("Referer") != matchRequest().MatchURL || r.Header.Get("User-Agent") != browserUserAgent {
			t.Error("resolver did not preserve script request headers")
		}
		return &http.Response{StatusCode: status, Header: http.Header{"Location": []string{location}}, Body: io.NopCloser(strings.NewReader("")), Request: r}, nil
	})
	return c
}

func TestListPaginationAndEmptyData(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("pages") != "1" || r.URL.Query().Get("size") != "10" || r.URL.Query().Has("page") {
			t.Errorf("wrong query: %s", r.URL.RawQuery)
		}
		_, _ = io.WriteString(w, `{"data":null,"page":1,"size":10,"total":0,"totalPages":0,"hasNext":false}`)
	}))
	defer server.Close()
	c := NewClient()
	c.endpoint = server.URL
	result, err := c.List(context.Background(), -3)
	if err != nil || result.Data == nil || result.Page != 1 || result.HasNext {
		t.Fatalf("result=%+v err=%v", result, err)
	}
}

func TestListSecondPageAndErrors(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		status     int
		wantError  bool
	}{
		{"page two", `{"data":[{"match_id":2400778,"team1":"FURIA","demo_link":"demo"}],"page":2,"size":10,"total":16,"totalPages":2,"hasNext":false}`, 200, false},
		{"server", "unavailable", 503, true},
		{"malformed", "{", 200, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Query().Get("pages") != "2" {
					t.Error("not page 2")
				}
				w.WriteHeader(tc.status)
				_, _ = io.WriteString(w, tc.body)
			}))
			defer server.Close()
			c := NewClient()
			c.endpoint = server.URL
			result, err := c.List(context.Background(), 2)
			if (err != nil) != tc.wantError {
				t.Fatalf("result=%+v err=%v", result, err)
			}
			if err == nil && (len(result.Data) != 1 || result.Data[0].Team1 != "FURIA" || result.Total != 16) {
				t.Fatalf("%+v", result)
			}
		})
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := NewClient().List(ctx, 1)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel: %v", err)
	}
}

func TestResolveRedirect(t *testing.T) {
	for _, status := range []int{301, 302, 303, 307, 308} {
		c := resolverClient(t, status, "//demo.hltv.org/demos/test.rar")
		got, err := c.resolveDemoURL(context.Background(), matchRequest())
		if err != nil || got != "https://demo.hltv.org/demos/test.rar" {
			t.Fatalf("status=%d url=%s err=%v", status, got, err)
		}
	}
	c := resolverClient(t, 302, "/demos/test.rar")
	got, err := c.resolveDemoURL(context.Background(), matchRequest())
	if err != nil || got != "https://www.hltv.org/demos/test.rar" {
		t.Fatalf("relative url=%s err=%v", got, err)
	}
}

func TestResolveRejectsUnsafeOrMissingLocations(t *testing.T) {
	for _, location := range []string{"", "http://demo.hltv.org/a.rar", "https://hltv.org.evil.test/a.rar", "https://127.0.0.1/a.rar", "https://demo.hltv.org:444/a.rar", "https://x@demo.hltv.org/a.rar", "https://demo.hltv.org/index.html"} {
		if _, err := resolverClient(t, 302, location).resolveDemoURL(context.Background(), matchRequest()); err == nil {
			t.Errorf("accepted %q", location)
		}
	}
	for _, status := range []int{200, 403, 404} {
		_, err := resolverClient(t, status, "").resolveDemoURL(context.Background(), matchRequest())
		if err == nil {
			t.Fatalf("accepted status %d", status)
		}
		if status == 403 && !strings.Contains(err.Error(), "Cloudflare") {
			t.Fatal(err)
		}
	}
}

func TestValidateRequest(t *testing.T) {
	if _, err := ValidateRequest(matchRequest()); err != nil {
		t.Fatal(err)
	}
	for _, change := range []func(*ImportRequest){
		func(r *ImportRequest) { r.MatchID = 0 },
		func(r *ImportRequest) { r.DemoLink = "https://evil.test/download/demo/1" },
		func(r *ImportRequest) { r.DemoLink = "https://www.hltv.org/download/demo/1?url=bad" },
		func(r *ImportRequest) { r.DemoLink = "https://www.hltv.org/download/demo/1/../../x" },
		func(r *ImportRequest) { r.MatchURL = "https://www.hltv.org/matches/2/other" },
		func(r *ImportRequest) { r.MatchURL = "http://www.hltv.org/matches/2400778/x" },
	} {
		r := matchRequest()
		change(&r)
		if _, err := ValidateRequest(r); err == nil {
			t.Errorf("accepted %+v", r)
		}
	}
	for _, raw := range []string{"https://demo.hltv.org/a.rar", "https://hltv.org/demos/a.RAR?key=value"} {
		u, _ := url.Parse(raw)
		if !isArchiveURL(u) {
			t.Errorf("rejected %s", raw)
		}
	}
}
