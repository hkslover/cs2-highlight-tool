package wanmei

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"cs2-highlight-tool-v2/internal/download"
)

type testTransport func(*http.Request) (*http.Response, error)

func (f testTransport) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func testAccount(root string) *Account {
	a := NewAccount(root)
	// Fake storage codec only for offline tests on non-Windows hosts.
	a.protect = func(b []byte) ([]byte, error) { return append([]byte("test:"), b...), nil }
	a.unprotect = func(b []byte) ([]byte, error) {
		if !strings.HasPrefix(string(b), "test:") {
			return nil, errors.New("bad blob")
		}
		return b[5:], nil
	}
	return a
}

func TestSMSLoginAndRestart(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	a := testAccount(root)
	const phone = "13900000000"
	const id = "76561198051245123"
	device := ""
	var paths []string
	a.http.Transport = testTransport(func(r *http.Request) (*http.Response, error) {
		paths = append(paths, r.URL.Path)
		if device == "" {
			device = r.Header.Get("deviceId")
		}
		if len(device) != 32 || device != r.Header.Get("deviceId") || r.Header.Get("appId") != "2" || r.Header.Get("appversion") != appVersion || r.Header.Get("platform") != "iOS" {
			t.Fatal("inconsistent passport headers")
		}
		switch r.URL.Path {
		case "/initcaptcha":
			return stubResponse(200, `{"code":0,"capTicket":"ticket"}`), nil
		case "/securitycode":
			q := r.URL.Query()
			if r.Method != "GET" || q.Get("mobilePhone") != phone || q.Get("capTicket") != "ticket" || q.Get("secCode") != "proof" || q.Get("reason") != "1" {
				t.Fatal("invalid SMS query")
			}
			return stubResponse(200, `{"code":0,"result":true}`), nil
		case "/account/login":
			var data map[string]any
			if r.Method != "POST" || json.NewDecoder(r.Body).Decode(&data) != nil || data["mobilePhone"] != phone || data["securityCode"] != "001234" || data["appId"] != float64(2) {
				t.Fatal("invalid login payload")
			}
			return stubResponse(200, `{"code":0,"description":"Success","result":{
				"loginResult":{"userType":1,"accountInfo":{
					"userId":123,"steamId":76561198051245123,"mobilePhone":"13900000000",
					"token":"session-token","create":1700000000000
				}}
			}}`), nil
		}
		t.Fatal("unexpected request")
		return nil, nil
	})
	verify := func(ctx context.Context, ticket string) (string, error) {
		if ticket != "ticket" || len(paths) != 1 {
			t.Fatal("unexpected challenge")
		}
		if !errors.Is(a.Logout(), errAuthBusy) {
			t.Fatal("concurrent account change")
		}
		return "proof", nil
	}
	if err := a.SendSMS(ctx, phone, verify); err != nil {
		t.Fatal(err)
	}
	if a.SendSMS(ctx, phone, verify) == nil || a.Login(ctx, "13900000001", "001234") == nil {
		t.Fatal("allowed resend or mismatched phone")
	}
	before := time.Now().Unix()
	if err := a.Login(ctx, phone, "001234"); err != nil {
		t.Fatal(err)
	}
	if a.Login(ctx, phone, "001234") == nil || len(paths) != 3 {
		t.Fatal("reused SMS challenge")
	}
	blob, err := os.ReadFile(a.path)
	if err != nil || strings.Contains(string(blob), `"13900000000"`) || strings.Contains(string(blob), `"001234"`) {
		t.Fatal("unexpected persisted data")
	}
	after := testAccount(root)
	s := after.Snapshot()
	if !after.HasPhoneLogin() || s.login == nil || s.login.SteamID != id || s.deviceID != device || s.login.Token != "session-token" {
		t.Fatal("incorrect restored session")
	}
	ts, err := strconv.ParseInt(s.login.ServerTime, 10, 64)
	if err != nil || ts < before || ts > time.Now().Unix() || len(s.login.ServerTime) != 10 {
		t.Fatal("incorrect login time")
	}
	if testAccount(t.TempDir()).HasPhoneLogin() {
		t.Fatal("cross-workspace login")
	}
	if err := after.Logout(); err != nil || after.HasPhoneLogin() || s.login == nil {
		t.Fatal("logout or immutable snapshot failed")
	}
}

func TestPhoneListAndImportWithoutLocalClient(t *testing.T) {
	oldHTTP, oldOSS, oldDownload, oldUnzip := HTTPRequestFn, OSSResolveHTTPDoFn, DownloadFileFn, UnzipFn
	t.Cleanup(func() {
		HTTPRequestFn, OSSResolveHTTPDoFn, DownloadFileFn, UnzipFn = oldHTTP, oldOSS, oldDownload, oldUnzip
	})
	const id = "76561198051245123"
	ctx := context.Background()
	a := testAccount(t.TempDir())
	if err := a.save(ctx, savedLogin{"session-token", id, 1711111111, "device"}); err != nil {
		t.Fatal(err)
	}
	s := a.Snapshot()
	HTTPRequestFn = func(r *http.Request, _ time.Duration) (*http.Response, error) {
		switch r.URL.String() {
		case matchListURL:
			body, _ := io.ReadAll(r.Body)
			if !strings.Contains(string(body), id) || r.Header.Get("token") != "session-token" {
				t.Fatal("wrong phone login")
			}
			return stubResponse(200, `{"code":0,"data":{"matchList":[]}}`), nil
		case publicIPAPI:
			return stubResponse(200, "1.2.3.4"), nil
		default:
			t.Fatal("unexpected local client lookup")
			return nil, nil
		}
	}
	OSSResolveHTTPDoFn = func(r *http.Request, _ time.Duration) (*http.Response, error) {
		if r.Header.Get("X-PWA-SteamId") != id || r.URL.Query().Get("access_token") != "session-token" {
			t.Fatal("missing credentials")
		}
		resp := stubResponse(302, "")
		resp.Header.Set("Location", "https://example.com/demo")
		return resp, nil
	}
	DownloadFileFn = func(_ string, dest string, _ download.ProgressFunc) error {
		return os.WriteFile(dest, []byte("archive"), 0600)
	}
	UnzipFn = func(_ context.Context, _, dir string) error {
		return os.WriteFile(filepath.Join(dir, "inner.dem"), []byte("PBDEMS2\x00data"), 0600)
	}
	result, err := s.ListRecentMatches(ctx, 1)
	if err != nil || result.Status != ClientReady || result.SteamID != id {
		t.Fatalf("list: %v %v", result, err)
	}
	dir := t.TempDir()
	path, err := s.ImportDemoContext(ctx, "123", dir, nil)
	if err != nil || path != filepath.Join(dir, "123.dem") {
		t.Fatalf("import: %v", err)
	}
	HTTPRequestFn = func(*http.Request, time.Duration) (*http.Response, error) { return stubResponse(401, ""), nil }
	result, err = s.ListRecentMatches(ctx, 2)
	if err != nil || result.Status != PhoneExpired {
		t.Fatal("expected expired status")
	}
	HTTPRequestFn = func(*http.Request, time.Duration) (*http.Response, error) { return stubResponse(503, ""), nil }
	if _, err = s.ListRecentMatches(ctx, 1); err == nil || !a.HasPhoneLogin() {
		t.Fatal("network failure should preserve credentials")
	}
}

func TestSMSFailures(t *testing.T) {
	ctx := context.Background()
	a := testAccount(t.TempDir())
	const phone = "13900000000"
	initBody := `{"code":0,"capTicket":"test","url":"https://example.org/"}`
	a.http.Transport = testTransport(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path == "/initcaptcha" {
			return stubResponse(200, initBody), nil
		}
		if r.URL.Path == "/securitycode" {
			return nil, errors.New(r.URL.String())
		}
		return stubResponse(200, `{"code":20001,"description":"private"}`), nil
	})
	if a.SendSMS(ctx, phone, nil) == nil {
		t.Fatal("unexpected page accepted")
	}
	initBody = `{"code":0,"capTicket":"test"}`
	if err := a.SendSMS(ctx, phone, func(context.Context, string) (string, error) { return "", context.Canceled }); !errors.Is(err, context.Canceled) {
		t.Fatal("cancel ignored")
	}
	if err := a.SendSMS(ctx, phone, func(context.Context, string) (string, error) { return "secret-proof", nil }); err == nil || strings.Contains(err.Error(), phone) || strings.Contains(err.Error(), "secret-proof") {
		t.Fatal("SMS error leaked query")
	}
	if a.pending.phone != "" {
		t.Fatal("failed send permitted login")
	}
	a.pending = challenge{phone, "device"}
	if err := a.Login(ctx, phone, "123456"); err == nil || strings.Contains(err.Error(), "private") {
		t.Fatal("bad code not handled")
	}
	if err := os.WriteFile(a.path, []byte("damaged"), 0600); err != nil {
		t.Fatal(err)
	}
	if !a.Snapshot().invalid {
		t.Fatal("unreadable login fell back to client")
	}
	if err := a.Logout(); err != nil || a.HasPhoneLogin() {
		t.Fatal("could not clear broken login")
	}
}

func TestSMSAccountResponsePaths(t *testing.T) {
	const phone = "13900000000"
	for _, tc := range []struct {
		name, result string
		valid        bool
	}{
		{"nested string ID", `{"loginResult":{"accountInfo":{"steamId":"76561198051245123","token":"wanted"}}}`, true},
		{"legacy accountInfo", `{"accountInfo":{"steamId":76561198051245123,"token":"wanted"}}`, true},
		{"legacy flat", `{"steamId":"76561198051245123","token":"wanted"}`, true},
		{"prefer nested account", `{"loginResult":{"accountInfo":{"steamId":76561198051245123,"token":"wanted"}},"accountInfo":{"steamId":76561198051245124,"token":"other"}}`, true},
		{"do not mix accounts", `{"loginResult":{"accountInfo":{"token":"wanted"}},"steamId":76561198051245123,"token":"other"}`, false},
		{"short ID", `{"loginResult":{"accountInfo":{"steamId":123,"token":"wanted"}}}`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := testAccount(t.TempDir())
			a.pending = challenge{phone, "device"}
			a.http.Transport = testTransport(func(*http.Request) (*http.Response, error) {
				return stubResponse(200, `{"code":0,"result":`+tc.result+`}`), nil
			})
			err := a.Login(context.Background(), phone, "123456")
			if !tc.valid {
				if err == nil || strings.Contains(err.Error(), "绑定") || a.HasPhoneLogin() {
					t.Fatalf("invalid account handling: %v", err)
				}
				return
			}
			got := a.Snapshot().login
			if err != nil || got == nil || got.SteamID != "76561198051245123" || got.Token != "wanted" {
				t.Fatalf("incorrect login result: %v", err)
			}
		})
	}
}

func TestPhoneSwitchPreservesOldLoginOnFailure(t *testing.T) {
	ctx := context.Background()
	a := testAccount(t.TempDir())
	const phone = "13900000000"
	if err := a.save(ctx, savedLogin{"previous", "76561198051245123", 1711111111, "device"}); err != nil {
		t.Fatal(err)
	}
	a.pending = challenge{phone, "device"}
	reply := `{"code":0,"result":{"accountInfo":{"token":"next","steamId":null}}}`
	a.http.Transport = testTransport(func(*http.Request) (*http.Response, error) { return stubResponse(200, reply), nil })
	if err := a.Login(ctx, phone, "123456"); err == nil || a.Snapshot().login.Token != "previous" {
		t.Fatal("missing SteamID replaced login")
	}
	reply = `{"code":0,"result":{"accountInfo":{"token":"next","steamId":"76561198051245124"}}}`
	protect := a.protect
	a.protect = func([]byte) ([]byte, error) { return nil, errors.New("unavailable") }
	if err := a.Login(ctx, phone, "123456"); err == nil || a.Snapshot().login.Token != "previous" {
		t.Fatal("encryption failure lost original login")
	}
	a.protect = protect
	if err := a.Login(ctx, phone, "123456"); err != nil || a.Snapshot().login.SteamID != "76561198051245124" {
		t.Fatal("account switch failed", err)
	}
}
