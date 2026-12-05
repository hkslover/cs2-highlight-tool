package download

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestFileRedirectPolicyRejectsBeforeFollowing(t *testing.T) {
	visited := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/next" {
			visited = true
			_, _ = w.Write([]byte("unexpected"))
			return
		}
		http.Redirect(w, r, "/next", http.StatusFound)
	}))
	defer server.Close()
	wantErr := errors.New("untrusted archive redirect")
	target := filepath.Join(t.TempDir(), "demos.rar")
	err := FileWithRedirectPolicyContext(context.Background(), server.URL, target, nil, func(*http.Request, []*http.Request) error { return wantErr })
	if !errors.Is(err, wantErr) || visited {
		t.Fatalf("err=%v visited=%v", err, visited)
	}
	if _, err := os.Stat(target); !os.IsNotExist(err) {
		t.Fatal("failed redirect left a target")
	}
	// Legacy callers retain the normal redirect behavior.
	if err := FileWithContext(context.Background(), server.URL, target, nil); err != nil || !visited {
		t.Fatalf("legacy redirect: %v visited=%v", err, visited)
	}
}
