package download

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestFileWithRequestContextUsesClientHeadersAndHTTP2(t *testing.T) {
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.ProtoMajor != 2 || r.Header.Get("User-Agent") != "source-test-agent" || r.Header.Get("Referer") != "https://source.test/match" {
			t.Error("source client/headers were not retained")
		}
		w.Header().Set("Content-Length", "7")
		_, _ = w.Write([]byte("archive"))
	}))
	server.EnableHTTP2 = true
	server.StartTLS()
	defer server.Close()
	client := NewHTTPClient()
	defer client.CloseIdleConnections()
	transport := client.Transport.(*http.Transport)
	transport.ForceAttemptHTTP2 = true
	transport.TLSClientConfig = server.Client().Transport.(*http.Transport).TLSClientConfig.Clone()
	req, _ := http.NewRequest(http.MethodGet, server.URL, nil)
	req.Header.Set("User-Agent", "source-test-agent")
	req.Header.Set("Referer", "https://source.test/match")
	target := filepath.Join(t.TempDir(), "demos.rar")
	var active []bool
	var percent []float64
	err := FileWithRequestContext(context.Background(), client, req, target, func(a bool, p float64, _ bool) {
		active = append(active, a)
		percent = append(percent, p)
	})
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(target)
	if err != nil || string(data) != "archive" {
		t.Fatalf("data=%q err=%v", data, err)
	}
	if len(active) != 3 || !active[0] || !active[1] || active[2] || percent[1] != 100 {
		t.Fatalf("progress=%v/%v", active, percent)
	}
	if req.Header.Get("User-Agent") != "source-test-agent" {
		t.Fatal("original request mutated")
	}
}

func TestFileWithRequestContextBindsTransferCancellation(t *testing.T) {
	// The supplied request belongs to a canceled context. The explicit transfer
	// context must replace it rather than silently canceling a new operation.
	old, cancel := context.WithCancel(context.Background())
	cancel()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok")) }))
	defer server.Close()
	req, _ := http.NewRequestWithContext(old, http.MethodGet, server.URL, nil)
	target := filepath.Join(t.TempDir(), "download.tmp")
	client := NewHTTPClient()
	defer client.CloseIdleConnections()
	if err := FileWithRequestContext(context.Background(), client, req, target, nil); err != nil {
		t.Fatal(err)
	}
	if err := FileWithRequestContext(old, client, req, target+".canceled", nil); !errors.Is(err, ErrCanceled) {
		t.Fatalf("err=%v", err)
	}
	if _, err := os.Stat(target + ".canceled"); !os.IsNotExist(err) {
		t.Fatal("pre-canceled download created a file")
	}
}

func TestHTTP2BodyIdleTimeoutIgnoresOtherStreamTraffic(t *testing.T) {
	oldTimeout := downloadIdleTimeout
	downloadIdleTimeout = 150 * time.Millisecond
	t.Cleanup(func() { downloadIdleTimeout = oldTimeout })
	idleStarted := make(chan string, 1)
	busyStarted := make(chan string, 1)
	release := make(chan struct{})
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.ProtoMajor != 2 {
			t.Error("expected HTTP/2")
		}
		_, _ = w.Write([]byte("first"))
		w.(http.Flusher).Flush()
		if r.URL.Path == "/idle" {
			idleStarted <- r.RemoteAddr
			<-r.Context().Done()
			return
		}
		busyStarted <- r.RemoteAddr
		ticker := time.NewTicker(5 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				if _, err := w.Write([]byte("busy")); err != nil {
					return
				}
				w.(http.Flusher).Flush()
			case <-release:
				return
			case <-r.Context().Done():
				return
			}
		}
	}))
	server.EnableHTTP2 = true
	server.StartTLS()
	defer server.Close()
	defer close(release)
	client := NewHTTPClient()
	defer client.CloseIdleConnections()
	transport := client.Transport.(*http.Transport)
	transport.ForceAttemptHTTP2 = true
	transport.TLSClientConfig = server.Client().Transport.(*http.Transport).TLSClientConfig.Clone()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	target := filepath.Join(t.TempDir(), "stalled.rar")
	errCh := make(chan error, 1)
	go func() {
		req, _ := http.NewRequest(http.MethodGet, server.URL+"/idle", nil)
		errCh <- FileWithRequestContext(ctx, client, req, target, nil)
	}()
	idleConn := <-idleStarted
	busyReq, _ := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+"/busy", nil)
	busy, err := client.Do(busyReq)
	if err != nil {
		t.Fatal(err)
	}
	defer busy.Body.Close()
	if busyConn := <-busyStarted; busyConn != idleConn {
		t.Fatal("test did not multiplex the same connection")
	}
	drained := make(chan struct{})
	go func() { _, _ = io.Copy(io.Discard, busy.Body); close(drained) }()
	err = <-errCh
	_ = busy.Body.Close()
	<-drained
	if err == nil || !strings.Contains(err.Error(), "下载读取超时") {
		t.Fatalf("idle err=%v", err)
	}
	if _, err := os.Stat(target); !os.IsNotExist(err) {
		t.Fatal("stalled archive retained")
	}
}

func TestFileWithRequestContextRejectsMissingDependencies(t *testing.T) {
	req, _ := http.NewRequest(http.MethodGet, "https://example.test/", nil)
	target := filepath.Join(t.TempDir(), "download.tmp")
	if err := FileWithRequestContext(context.Background(), nil, req, target, nil); err == nil {
		t.Fatal("nil client accepted")
	}
	if err := FileWithRequestContext(context.Background(), &http.Client{}, nil, target, nil); err == nil {
		t.Fatal("nil request accepted")
	}
}
