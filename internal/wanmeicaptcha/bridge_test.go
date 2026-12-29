package wanmeicaptcha

import (
	"strings"
	"testing"

	"cs2-highlight-tool-v2/internal/wanmei"
)

func TestReplyBoundToOriginAndChallenge(t *testing.T) {
	raw := `{"type":"verifyFinish","data":{"ticket":"abc","appid":"20041","ecCode":"proof"}}`
	if r := readReply(wanmei.CaptchaURL, "abc", raw); r.Status != "ok" || r.Code != "proof" {
		t.Fatal("valid result rejected")
	}
	for _, tc := range []struct{ source, ticket, message string }{
		{"https://example.org", "abc", raw},
		{wanmei.CaptchaURL, "other", raw},
		{wanmei.CaptchaURL, "abc", strings.Replace(raw, "20041", "other", 1)},
		{wanmei.CaptchaURL, "abc", strings.Replace(raw, "proof", "", 1)},
		{wanmei.CaptchaURL, "abc", "{}"},
	} {
		if r := readReply(tc.source, tc.ticket, tc.message); r.Status != "" || r.Code != "" {
			t.Fatal("unexpected result accepted")
		}
	}
	if r := readReply(wanmei.CaptchaURL, "abc", `{"type":"ticketInvalid"}`); r.Status != "expired" {
		t.Fatal("ticket expiry ignored")
	}
}
