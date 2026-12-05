package matches

import (
	"net/http"
	"testing"
)

func TestArchiveRedirectPolicyEveryHop(t *testing.T) {
	for _, raw := range []string{"https://demo.hltv.org/a.rar", "https://cdn.hltv.org/b.rar"} {
		req, _ := http.NewRequest(http.MethodGet, raw, nil)
		if err := archiveRedirectPolicy(req, []*http.Request{{}}); err != nil {
			t.Fatal(err)
		}
		if err := archiveRedirectPolicy(req, make([]*http.Request, 10)); err == nil {
			t.Fatal("redirect loop not bounded")
		}
	}
	for _, raw := range []string{"http://demo.hltv.org/a.rar", "https://evil.test/a.rar", "https://hltv.org.evil.test/a.rar", "https://demo.hltv.org/index.html"} {
		req, _ := http.NewRequest(http.MethodGet, raw, nil)
		if err := archiveRedirectPolicy(req, []*http.Request{{}, {}}); err == nil {
			t.Fatalf("accepted %s", raw)
		}
	}
}
